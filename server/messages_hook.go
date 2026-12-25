package main

import (
	"github.com/mattermost/mattermost-server/v6/model"
	"github.com/mattermost/mattermost-server/v6/plugin"
)

func (p *Plugin) MessageHasBeenPosted(c *plugin.Context, post *model.Post) {
	if post.UserId != p.BotUserID {
		if user := p.getAppUserFromPostId(post.RootId); user != nil {
			if err := user.SendMessage(post.Message, p.getReplyUser(post.UserId)); err != nil {
				p.API.LogError(
					"failed to send message to app user",
					"channel_id", post.ChannelId,
					"user_id", post.UserId,
					"error", err.Error(),
				)
			}
		}
	}
}

// getReplyUser returns the public info of a Mattermost user, or nil if the lookup fails.
func (p *Plugin) getReplyUser(userId string) *ReplyUser {
	user, err := p.API.GetUser(userId)
	if err != nil {
		p.API.LogError("failed to get reply author", "user_id", userId, "error", err.Error())
		return nil
	}
	return newReplyUser(user)
}

func newReplyUser(user *model.User) *ReplyUser {
	return &ReplyUser{
		Name:  user.GetDisplayName(model.ShowFullName),
		Email: user.Email,
	}
}

func (p *Plugin) getAppUserFromPostId(postId string) *AppUser {
	for _, user := range p.Users {
		if postId != "" && user.postId == postId {
			return user
		}
	}
	return nil
}
