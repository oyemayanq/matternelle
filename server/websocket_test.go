package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/mattermost/mattermost-server/v6/model"
	"github.com/mattermost/mattermost-server/v6/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// runVisitor sends cmds to the plugin over a real WebSocket, disconnects, and waits for the handler to finish.
func runVisitor(t *testing.T, p *Plugin, cmds ...Command) {
	t.Helper()
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		p.ws(w, r)
	}))
	defer srv.Close()

	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err)
	defer client.Close()
	for _, cmd := range cmds {
		require.NoError(t, client.WriteJSON(cmd))
	}
	require.NoError(t, client.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")))

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the WebSocket handler did not finish")
	}
}

func TestLocationIsPostedInVisitorThread(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)
	api.On("KVGet", nbUsersChatKey).Return(nil, nil)
	api.On("LogError", "websocket read json:", "err", mock.Anything).Return()
	var posts []*model.Post
	api.On("CreatePost", mock.Anything).Run(func(args mock.Arguments) {
		posts = append(posts, args.Get(0).(*model.Post))
	}).Return(&model.Post{Id: "root"}, nil)

	p := &Plugin{BotUserID: "bot", Applications: []*App{{Name: "app", Token: "token", ChannelId: "channel"}}}
	p.SetAPI(api)
	runVisitor(t, p,
		Command{Command: "tokenApp", AppUserToken: "token"},
		Command{Command: "msg", Msg: "hello"},
		Command{Command: "location", Msg: "Paris, France"},
	)

	require.Len(t, posts, 2) // nothing is posted on connect or disconnect
	assert.Equal(t, "hello", posts[0].Message)
	assert.Equal(t, "📍 User Location \n\t Paris, France", posts[1].Message)
	assert.Equal(t, "root", posts[1].RootId)
	assert.Equal(t, "channel", posts[1].ChannelId)
	assert.Equal(t, "bot", posts[1].UserId)
}

func TestLocationWithoutTokenIsNotPosted(t *testing.T) {
	api := &plugintest.API{}
	defer api.AssertExpectations(t)
	api.On("KVGet", nbUsersChatKey).Return(nil, nil)
	api.On("LogError", "can't deliver location because no token").Return().Once()
	api.On("LogError", "websocket read json:", "err", mock.Anything).Return()

	p := &Plugin{BotUserID: "bot"}
	p.SetAPI(api)
	runVisitor(t, p, Command{Command: "location", Msg: "Paris, France"})

	api.AssertNotCalled(t, "CreatePost", mock.Anything)
}

func TestConnectAndDisconnectPostNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		token   string
		invalid bool
	}{
		"valid token":   {token: "token"},
		"unknown token": {token: "other", invalid: true},
	} {
		t.Run(name, func(t *testing.T) {
			api := &plugintest.API{}
			defer api.AssertExpectations(t)
			api.On("KVGet", nbUsersChatKey).Return(nil, nil)
			api.On("LogError", "websocket read json:", "err", mock.Anything).Return()
			if tc.invalid {
				api.On("LogError", "err new token app user", "err", mock.Anything).Return().Once()
			}

			p := &Plugin{BotUserID: "bot", Applications: []*App{{Name: "app", Token: "token", ChannelId: "channel"}}}
			p.SetAPI(api)
			runVisitor(t, p, Command{Command: "tokenApp", AppUserToken: tc.token})

			api.AssertNotCalled(t, "CreatePost", mock.Anything)
			assert.Empty(t, p.Users)
		})
	}
}
