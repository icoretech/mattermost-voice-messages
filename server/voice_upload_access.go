package main

import (
	"net/http"

	"github.com/mattermost/mattermost/server/public/model"
)

func (p *Plugin) authorizeVoiceUpload(userID string, req voiceMessageRequest, limits voiceLimits) *handlerError {
	if member, appErr := p.API.GetChannelMember(req.channelID, userID); appErr != nil || member == nil {
		return &handlerError{message: "Not a channel member", status: http.StatusForbidden}
	}

	if !p.API.HasPermissionToChannel(userID, req.channelID, model.PermissionCreatePost) {
		return &handlerError{message: "Missing create post permission", status: http.StatusForbidden}
	}

	if !p.API.HasPermissionToChannel(userID, req.channelID, model.PermissionUploadFile) {
		return &handlerError{message: "Missing upload file permission", status: http.StatusForbidden}
	}

	channel, appErr := p.API.GetChannel(req.channelID)
	if appErr != nil {
		return appHandlerError(appErr, "Could not get channel")
	}
	if channel == nil || channel.DeleteAt != 0 {
		return &handlerError{message: "Channel is unavailable or archived", status: http.StatusForbidden}
	}

	if limits.uploadPoliciesEnabled && channel.PolicyEnforced && (len(channel.PolicyActions) == 0 || channel.HasPolicyAction(model.AccessControlPolicyActionUploadFileAttachment)) {
		// The plugin API can evaluate an existing file, but cannot authorize
		// a new channel upload against a permission policy.
		return &handlerError{message: "Use a standard Mattermost attachment in this policy-controlled channel", status: http.StatusForbidden}
	}
	if limits.teamRestrictedDMs && (channel.Type == model.ChannelTypeDirect || channel.Type == model.ChannelTypeGroup) {
		allowed, appErr := p.membersShareTeam(channel.Id)
		if appErr != nil {
			return appHandlerError(appErr, "Could not verify the shared team for this conversation")
		}
		if !allowed {
			return &handlerError{message: "Voice messages require a shared team in this conversation", status: http.StatusForbidden}
		}
	}

	if req.rootID != "" {
		rootPost, appErr := p.API.GetPost(req.rootID)
		if appErr != nil || rootPost == nil || rootPost.ChannelId != req.channelID || rootPost.RootId != "" || rootPost.DeleteAt != 0 || rootPost.Type == model.PostTypeBurnOnRead {
			return &handlerError{message: "Invalid root post", status: http.StatusBadRequest}
		}
	}
	return nil
}

// The plugin SDK creates posts without a user session. On servers which
// restrict conversations to teammates, verify a common active team before
// storing a recording. Treat bots as participants too: exemptions used by the
// native posting path are not part of the public plugin API.
func (p *Plugin) membersShareTeam(channelID string) (bool, *model.AppError) {
	users, err := p.API.GetUsersInChannel(channelID, model.ChannelSortByUsername, 0, model.ChannelGroupMaxUsers+1)
	if err != nil {
		return false, err
	}
	if len(users) > model.ChannelGroupMaxUsers {
		return false, nil
	}
	var common map[string]bool
	for _, user := range users {
		if user == nil {
			return false, nil
		}
		if user.DeleteAt != 0 {
			continue
		}
		teams, err := p.API.GetTeamsForUser(user.Id)
		if err != nil {
			return false, err
		}
		next := make(map[string]bool, len(teams))
		for _, team := range teams {
			if team != nil && team.DeleteAt == 0 && (common == nil || common[team.Id]) {
				next[team.Id] = true
			}
		}
		if len(next) == 0 {
			return false, nil
		}
		common = next
	}
	return len(common) > 0, nil
}
