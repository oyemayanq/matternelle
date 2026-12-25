package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/mattermost/mattermost-server/v6/model"
	"github.com/mattermost/mattermost-server/v6/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMessageHasBeenPostedSendsReplyAuthor(t *testing.T) {
	for name, tc := range map[string]struct {
		user     *model.User
		err      *model.AppError
		expected string
	}{
		"full name": {
			user:     &model.User{Username: "jane", FirstName: "Jane", LastName: "Doe", Email: "jane@example.com"},
			expected: `{"command":"msg","msg":"hello","user":{"name":"Jane Doe","email":"jane@example.com"}}`,
		},
		"username fallback": {
			user:     &model.User{Username: "jane", Email: "jane@example.com"},
			expected: `{"command":"msg","msg":"hello","user":{"name":"jane","email":"jane@example.com"}}`,
		},
		"failed lookup": {
			err:      model.NewAppError("GetUser", "not_found", nil, "", http.StatusNotFound),
			expected: `{"command":"msg","msg":"hello","user":null}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			api := &plugintest.API{}
			defer api.AssertExpectations(t)
			api.On("GetUser", "author").Return(tc.user, tc.err)
			if tc.err != nil {
				api.On("LogError", "failed to get reply author", "user_id", "author", "error", mock.Anything).Return()
			}
			p := &Plugin{BotUserID: "bot"}
			p.SetAPI(api)

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer c.Close()
				p.Users = []*AppUser{{p: p, c: c, postId: "root"}}
				p.MessageHasBeenPosted(nil, &model.Post{UserId: "author", RootId: "root", Message: "hello"})
			}))
			defer srv.Close()

			client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
			require.NoError(t, err)
			defer client.Close()
			var got json.RawMessage
			require.NoError(t, client.ReadJSON(&got))
			assert.JSONEq(t, tc.expected, string(got))
		})
	}
}
