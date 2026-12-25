package main

import (
	"github.com/pkg/errors"
)

func (p *Plugin) NewAppUser(u *AppUser) error {
	p.Users = append(p.Users, u)
	return nil
}

func (p *Plugin) NewAppUserToken(u *AppUser, appUserToken string) error {
	u.Token = appUserToken
	_, err := p.getChannelIdFromToken(appUserToken)
	return err
}

func (p *Plugin) AppUserLeave(u *AppUser) {
	var newUsers []*AppUser
	for _, user := range p.Users {
		if u != user {
			newUsers = append(newUsers, user)
		}
	}
	p.Users = newUsers
}

func (p *Plugin) NewMessageFromAppUser(user *AppUser, msg string) error {
	postID, err := p.PostUserMessage(user, msg)
	if err != nil {
		return errors.Wrap(err, "can't post msg of user app msg to MM")
	}
	if user.postId == "" {
		user.postId = postID
	}
	return nil
}
