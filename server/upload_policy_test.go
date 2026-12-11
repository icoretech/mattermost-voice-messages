package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAttachmentSwitchControlsRecorderAndSubmission(t *testing.T) {
	config := testServerConfig(20 * bytesPerMiB)
	config.FileSettings.EnableFileAttachments = new(false)
	api := &plugintest.API{}
	api.On("GetConfig").Return(config).Twice()
	p := &Plugin{}
	p.SetAPI(api)
	p.router = p.initRouter()
	rec := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/config", nil)
	request.Header.Set("Mattermost-User-Id", model.NewId())
	p.ServeHTTP(nil, rec, request)
	require.Equal(t, http.StatusOK, rec.Code)
	var cfg clientConfiguration
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cfg))
	require.False(t, cfg.VoiceMessagesEnabled)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/voice-messages", bytes.NewBufferString("not even multipart"))
	req.Header.Set("Mattermost-User-Id", model.NewId())
	rec = httptest.NewRecorder()
	p.ServeHTTP(nil, rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
	api.AssertExpectations(t)
}

func TestVoiceUploadRejectsRepliesToNonRootAndBurnOnReadPostsBeforeUpload(t *testing.T) {
	for _, root := range []*model.Post{{RootId: model.NewId()}, {Type: model.PostTypeBurnOnRead}, {DeleteAt: 1}} {
		api := &plugintest.API{}
		uid, cid, rid := model.NewId(), model.NewId(), model.NewId()
		root.Id, root.ChannelId = rid, cid
		api.On("GetConfig").Return(testServerConfig(bytesPerMiB)).Once()
		api.On("GetChannelMember", cid, uid).Return(&model.ChannelMember{}, (*model.AppError)(nil)).Once()
		api.On("HasPermissionToChannel", uid, cid, model.PermissionCreatePost).Return(true).Once()
		api.On("HasPermissionToChannel", uid, cid, model.PermissionUploadFile).Return(true).Once()
		api.On("GetChannel", cid).Return(&model.Channel{Id: cid}, (*model.AppError)(nil)).Once()
		api.On("GetPost", rid).Return(root, (*model.AppError)(nil)).Once()
		p := &Plugin{}
		p.SetAPI(api)
		p.router = p.initRouter()
		req := newVoiceMultipartRequest(t, map[string]string{"channel_id": cid, "root_id": rid, "duration_ms": "100"}, "voice.webm", "audio/webm", validWebMAudioBytes())
		req.Header.Set("Mattermost-User-Id", uid)
		rec := httptest.NewRecorder()
		p.ServeHTTP(nil, rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		api.AssertExpectations(t)
	}
}

type disconnectedResponse struct{ http.ResponseWriter }

func (disconnectedResponse) Header() http.Header { return nil }

func TestDisconnectedHTTPStreamReturnsBeforeRouting(t *testing.T) {
	p := &Plugin{}
	p.router = p.initRouter()
	rec := httptest.NewRecorder()
	p.ServeHTTP(nil, disconnectedResponse{rec}, httptest.NewRequest(http.MethodGet, "/api/v1/config", nil))
	require.Empty(t, rec.Body.String())
}

func TestVoiceUploadChecksChannelPolicyBeforeStoring(t *testing.T) {
	for _, tc := range []struct {
		name    string
		channel *model.Channel
		site    func(*model.Config)
		setup   func(*plugintest.API, string)
		allowed bool
	}{
		{name: "upload permission policy", channel: &model.Channel{PolicyEnforced: true, PolicyActions: map[string]bool{model.AccessControlPolicyActionUploadFileAttachment: true}}, site: enableTestAttributePolicies},
		{name: "unknown enforced policy actions", channel: &model.Channel{PolicyEnforced: true}, site: enableTestAttributePolicies},
		{name: "unrelated policy", channel: &model.Channel{PolicyEnforced: true, PolicyActions: map[string]bool{model.AccessControlPolicyActionDownloadFileAttachment: true}}, site: enableTestAttributePolicies, allowed: true},
		{name: "restricted direct conversation", channel: &model.Channel{Type: model.ChannelTypeDirect}, site: restrictTestDMs, setup: func(api *plugintest.API, channelID string) {
			users := []*model.User{{Id: model.NewId()}, {Id: model.NewId()}}
			api.On("GetUsersInChannel", channelID, model.ChannelSortByUsername, 0, model.ChannelGroupMaxUsers+1).Return(users, (*model.AppError)(nil)).Once()
			for _, u := range users {
				api.On("GetTeamsForUser", u.Id).Return([]*model.Team{{Id: model.NewId()}}, (*model.AppError)(nil)).Once()
			}
		}},
		{name: "shared team group conversation", channel: &model.Channel{Type: model.ChannelTypeGroup}, site: restrictTestDMs, setup: func(api *plugintest.API, channelID string) {
			users := []*model.User{{Id: model.NewId()}, {Id: model.NewId()}, {Id: model.NewId()}}
			shared := model.NewId()
			api.On("GetUsersInChannel", channelID, model.ChannelSortByUsername, 0, model.ChannelGroupMaxUsers+1).Return(users, (*model.AppError)(nil)).Once()
			for _, u := range users {
				api.On("GetTeamsForUser", u.Id).Return([]*model.Team{{Id: model.NewId()}, {Id: shared}}, (*model.AppError)(nil)).Once()
			}
		}, allowed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := testServerConfig(bytesPerMiB)
			tc.site(config)
			api := &plugintest.API{}
			uid, cid := model.NewId(), model.NewId()
			tc.channel.Id = cid
			p := &Plugin{}
			p.SetAPI(api)
			p.router = p.initRouter()
			req := newVoiceMultipartRequest(t, map[string]string{"channel_id": cid, "duration_ms": "100"}, "voice.webm", "audio/webm", validWebMAudioBytes())
			req.Header.Set("Mattermost-User-Id", uid)
			api.On("GetConfig").Return(config).Once()
			api.On("GetChannelMember", cid, uid).Return(&model.ChannelMember{}, (*model.AppError)(nil)).Once()
			api.On("HasPermissionToChannel", uid, cid, model.PermissionCreatePost).Return(true).Once()
			api.On("HasPermissionToChannel", uid, cid, model.PermissionUploadFile).Return(true).Once()
			api.On("GetChannel", cid).Return(tc.channel, (*model.AppError)(nil)).Once()
			if tc.setup != nil {
				tc.setup(api, cid)
			}
			rec := httptest.NewRecorder()
			if tc.allowed {
				fileID := model.NewId()
				api.On("UploadFile", validWebMAudioBytes(), cid, mock.Anything).Return(&model.FileInfo{Id: fileID}, (*model.AppError)(nil)).Once()
				api.On("CreatePost", mock.Anything).Return(&model.Post{Id: model.NewId(), FileIds: model.StringArray{fileID}}, (*model.AppError)(nil)).Once()
			}
			p.ServeHTTP(nil, rec, req)
			if tc.allowed {
				require.Equal(t, http.StatusCreated, rec.Code)
			} else {
				require.Equal(t, http.StatusForbidden, rec.Code)
			}
			api.AssertExpectations(t)
		})
	}
}
func enableTestAttributePolicies(config *model.Config) {
	config.AccessControlSettings.EnableAttributeBasedAccessControl = new(true)
	config.FeatureFlags = &model.FeatureFlags{PermissionPolicies: true}
}
func restrictTestDMs(config *model.Config) {
	config.TeamSettings.RestrictDirectMessage = new(string(model.DirectMessageTeam))
}

func TestUploadOnlyConfirmsPostsWithStoredAttachment(t *testing.T) {
	for _, scenario := range []string{"missing file response", "missing post response", "post attachment omitted"} {
		t.Run(scenario, func(t *testing.T) {
			api := &plugintest.API{}
			uid, cid := model.NewId(), model.NewId()
			api.On("GetConfig").Return(testServerConfig(bytesPerMiB)).Once()
			api.On("GetChannelMember", cid, uid).Return(&model.ChannelMember{}, (*model.AppError)(nil)).Once()
			api.On("HasPermissionToChannel", uid, cid, model.PermissionCreatePost).Return(true).Once()
			api.On("HasPermissionToChannel", uid, cid, model.PermissionUploadFile).Return(true).Once()
			api.On("GetChannel", cid).Return(&model.Channel{Id: cid}, (*model.AppError)(nil)).Once()
			var file *model.FileInfo
			if scenario != "missing file response" {
				file = &model.FileInfo{Id: model.NewId()}
			}
			api.On("UploadFile", mock.Anything, cid, mock.Anything).Return(file, (*model.AppError)(nil)).Once()
			if file != nil {
				var post *model.Post
				if scenario == "post attachment omitted" {
					post = &model.Post{Id: model.NewId()}
					api.On("LogWarn", "voice post created without its attachment", "post_id", post.Id, "file_id", file.Id).Once()
				}
				api.On("CreatePost", mock.Anything).Return(post, (*model.AppError)(nil)).Once()
			}
			p := &Plugin{}
			p.SetAPI(api)
			p.router = p.initRouter()
			req := newVoiceMultipartRequest(t, map[string]string{"channel_id": cid, "duration_ms": "100"}, "voice.webm", "audio/webm", validWebMAudioBytes())
			req.Header.Set("Mattermost-User-Id", uid)
			rec := httptest.NewRecorder()
			p.ServeHTTP(nil, rec, req)
			require.Equal(t, http.StatusBadGateway, rec.Code)
			api.AssertExpectations(t)
		})
	}
}
