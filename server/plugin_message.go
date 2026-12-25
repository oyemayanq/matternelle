package main

import (
	"fmt"

	"github.com/mattermost/mattermost-server/v6/model"
	"github.com/pkg/errors"
)

func (p *Plugin) PostPluginMessage(channelId string, msg string) (string, error) {
	post, err := p.API.CreatePost(&model.Post{
		UserId:    p.BotUserID,
		ChannelId: channelId,
		Message:   msg,
	})
	if err != nil {
		return "", errors.Wrap(err, "can't create post in postPluginMessage")
	}
	return post.Id, nil
}

func (p *Plugin) getChannelIdFromToken(token string) (string, error) {
	for _, app := range p.Applications {
		if token == app.Token {
			return app.ChannelId, nil
		}
	}
	return "", fmt.Errorf("No app found for token %s", token)
}

func (p *Plugin) PostUserMessage(user *AppUser, msg string) (string, error) {
	channelId, err := p.getChannelIdFromToken(user.Token)
	if err != nil {
		return "", err
	}
	post, err2 := p.API.CreatePost(&model.Post{
		UserId:    p.BotUserID,
		ChannelId: channelId,
		RootId:    user.postId,
		Message:   msg,
	})
	if err2 != nil {
		return "", errors.Wrap(err2, "can't create post in postPluginMessage")
	}
	return post.Id, nil
}
