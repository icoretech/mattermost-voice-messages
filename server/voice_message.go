package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
)

const multipartOverheadBytes = 1 * 1024 * 1024
const voiceWaveformBarCount = 24

type voiceMessageRequest struct {
	channelID  string
	rootID     string
	durationMS int64
	mimeType   string
	waveform   []any
	data       []byte
	transcript string
}

type voiceMessageFormFields struct {
	channelID  string
	rootID     string
	durationMS int64
	waveform   []any
	transcript string
}

type voiceMessageResponse struct {
	Post     *model.Post     `json:"post"`
	FileInfo *model.FileInfo `json:"file_info"`
}

type handlerError struct {
	message string
	status  int
}

func (p *Plugin) handleCreateVoiceMessage(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("Mattermost-User-ID")
	if userID == "" {
		http.Error(w, "Not authorized", http.StatusUnauthorized)
		return
	}

	configuration := p.getConfiguration()
	if !configuration.voiceMessagesEnabled() {
		http.Error(w, "Voice messages are disabled", http.StatusForbidden)
		return
	}

	limits, err := p.voiceLimits(configuration)
	if err != nil {
		http.Error(w, "Voice message limits are unavailable", http.StatusServiceUnavailable)
		return
	}
	if !limits.attachmentsEnabled {
		http.Error(w, "Mattermost file attachments are disabled", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, limits.maxBytes+multipartOverheadBytes)
	req, handlerErr := parseVoiceMessageRequest(r, limits.maxBytes, configuration.clientTranscriptionEnabled())
	if handlerErr != nil {
		http.Error(w, handlerErr.message, handlerErr.status)
		return
	}

	if limits.maxDurationMS > 0 && (req.durationMS <= 0 || req.durationMS > limits.maxDurationMS) {
		http.Error(w, "duration_ms must be positive and within the recording duration limit", http.StatusBadRequest)
		return
	}

	if err := p.authorizeVoiceUpload(userID, req, limits); err != nil {
		http.Error(w, err.message, err.status)
		return
	}

	filename := model.SanitizeFilename("voice-message-" + strconv.FormatInt(time.Now().UnixMilli(), 10) + extensionForMime(req.mimeType))
	if !model.IsValidFilename(filename) {
		http.Error(w, "Invalid generated filename", http.StatusInternalServerError)
		return
	}

	fileInfo, appErr := p.API.UploadFile(req.data, req.channelID, filename)
	if appErr != nil {
		err := appHandlerError(appErr, "Could not upload voice message")
		http.Error(w, err.message, err.status)
		return
	}

	if fileInfo == nil || !model.IsValidId(fileInfo.Id) {
		http.Error(w, "Mattermost did not confirm the voice file upload", http.StatusBadGateway)
		return
	}

	post := buildVoiceMessagePost(userID, req, fileInfo)
	createdPost, appErr := p.API.CreatePost(post)
	if appErr != nil {
		p.API.LogWarn("voice message file uploaded but post creation failed", "file_id", fileInfo.Id, "channel_id", req.channelID)
		err := appHandlerError(appErr, "Could not create voice message post")
		http.Error(w, err.message, err.status)
		return
	}

	if createdPost == nil || !model.IsValidId(createdPost.Id) {
		http.Error(w, "Mattermost did not confirm voice post creation; check the channel before retrying", http.StatusBadGateway)
		return
	}
	if !slices.Contains(createdPost.FileIds, fileInfo.Id) {
		p.API.LogWarn("voice post created without its attachment", "post_id", createdPost.Id, "file_id", fileInfo.Id)
		http.Error(w, "The post was created without its audio attachment", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(voiceMessageResponse{Post: createdPost, FileInfo: fileInfo}); err != nil {
		p.API.LogError("failed to encode voice message response", "error", err.Error())
	}
}

func parseVoiceMessageRequest(r *http.Request, maxBytes int64, allowTranscript bool) (parsed voiceMessageRequest, handlerErr *handlerError) {
	defer func() {
		if r.MultipartForm != nil {
			if err := r.MultipartForm.RemoveAll(); err != nil && handlerErr == nil {
				parsed = voiceMessageRequest{}
				handlerErr = &handlerError{message: "Could not clean up voice message upload", status: http.StatusInternalServerError}
			}
		}
	}()
	if err := r.ParseMultipartForm(multipartOverheadBytes); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return voiceMessageRequest{}, &handlerError{message: "Voice message too large", status: http.StatusRequestEntityTooLarge}
		}
		return voiceMessageRequest{}, &handlerError{message: "Invalid multipart form", status: http.StatusBadRequest}
	}

	fields, handlerErr := parseVoiceMessageFormFields(r, allowTranscript)
	if handlerErr != nil {
		return voiceMessageRequest{}, handlerErr
	}

	audio, handlerErr := parseVoiceAudioPart(r, maxBytes)
	if handlerErr != nil {
		return voiceMessageRequest{}, handlerErr
	}

	return voiceMessageRequest{
		channelID:  fields.channelID,
		rootID:     fields.rootID,
		durationMS: fields.durationMS,
		mimeType:   audio.mimeType,
		waveform:   fields.waveform,
		data:       audio.data,
		transcript: fields.transcript,
	}, nil
}

func parseVoiceMessageFormFields(r *http.Request, allowTranscript bool) (voiceMessageFormFields, *handlerError) {
	channelID := r.FormValue("channel_id")
	if !model.IsValidId(channelID) {
		return voiceMessageFormFields{}, &handlerError{message: "Invalid channel_id", status: http.StatusBadRequest}
	}

	rootID := r.FormValue("root_id")
	if rootID != "" && !model.IsValidId(rootID) {
		return voiceMessageFormFields{}, &handlerError{message: "Invalid root_id", status: http.StatusBadRequest}
	}

	durationMS := int64(0)
	if durationValue := r.FormValue("duration_ms"); durationValue != "" {
		parsed, err := strconv.ParseInt(durationValue, 10, 64)
		if err != nil || parsed < 0 || parsed > maxSafeJSONInteger {
			return voiceMessageFormFields{}, &handlerError{message: "Invalid duration_ms", status: http.StatusBadRequest}
		}
		durationMS = parsed
	}

	waveform, handlerErr := parseVoiceWaveform(r.FormValue("waveform"))
	if handlerErr != nil {
		return voiceMessageFormFields{}, handlerErr
	}

	transcript := ""
	if allowTranscript {
		transcript = normalizeVoiceTranscript(r.FormValue("transcript"))
	}

	return voiceMessageFormFields{channelID: channelID, rootID: rootID, durationMS: durationMS, waveform: waveform, transcript: transcript}, nil
}

func normalizeVoiceTranscript(value string) string {
	normalized := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n"))
	if normalized == "" {
		return ""
	}

	// Keep transcripts compatible with servers using the legacy 64 KiB post column.
	limit := model.PostMessageMaxRunesV2 - 1
	runeCount := 0
	cutoff := len(normalized)
	for index := range normalized {
		if runeCount == limit {
			cutoff = index
		}
		runeCount++
		if runeCount > model.PostMessageMaxRunesV2 {
			return normalized[:cutoff] + "…"
		}
	}

	return normalized
}

func parseVoiceWaveform(value string) ([]any, *handlerError) {
	if value == "" {
		return nil, nil
	}

	var peaks []float64
	if err := json.Unmarshal([]byte(value), &peaks); err != nil {
		return nil, &handlerError{message: "Invalid waveform", status: http.StatusBadRequest}
	}
	if len(peaks) != voiceWaveformBarCount {
		return nil, &handlerError{message: "Invalid waveform", status: http.StatusBadRequest}
	}

	waveform := make([]any, len(peaks))
	for index, peak := range peaks {
		if peak < 0 || peak > 1 {
			return nil, &handlerError{message: "Invalid waveform", status: http.StatusBadRequest}
		}
		waveform[index] = peak
	}

	return waveform, nil
}

func buildVoiceMessageProps(fileInfo *model.FileInfo, mimeType string, durationMS int64, size int64, waveform []any) map[string]any {
	filename := fileInfo.Name
	if filename == "" {
		filename = "voice-message" + extensionForMime(mimeType)
	}

	voiceMessage := map[string]any{
		"version":     1,
		"file_id":     fileInfo.Id,
		"filename":    filename,
		"mime_type":   mimeType,
		"duration_ms": durationMS,
		"size":        size,
	}
	if len(waveform) > 0 {
		voiceMessage["waveform"] = waveform
	}

	return voiceMessage
}

func buildVoiceMessagePost(userID string, req voiceMessageRequest, fileInfo *model.FileInfo) *model.Post {
	return &model.Post{
		UserId:    userID,
		ChannelId: req.channelID,
		RootId:    req.rootID,
		Message:   req.transcript,
		FileIds:   []string{fileInfo.Id},
		Props: model.StringInterface{
			"voice_message": buildVoiceMessageProps(fileInfo, req.mimeType, req.durationMS, int64(len(req.data)), req.waveform),
		},
	}
}

func extensionForMime(mimeType string) string {
	_, extension, ok := detectVoiceAudio(mimeType)
	if !ok {
		return ""
	}
	return extension
}

func appHandlerError(appErr *model.AppError, fallback string) *handlerError {
	status := appErr.StatusCode
	if status == 0 {
		status = http.StatusInternalServerError
	}
	message := appErr.Message
	if message == "" {
		message = fallback
	}
	return &handlerError{status: status, message: message}
}
