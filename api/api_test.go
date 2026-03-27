package api

import (
	"context"
	tg "pact_go/gen"
	"pact_go/internal/client"
	"pact_go/internal/session"
	"pact_go/internal/store"
	custom "pact_go/pkg/errors"
	"pact_go/pkg/logger"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func init() {
	logger.Run()
}

func TestNew(t *testing.T) {
	s := store.New()
	c := client.New(123, "hash")

	server := New(s, c)

	if server == nil {
		t.Fatal("New() returned nil")
	}
	if server.store != s {
		t.Error("New() store not set correctly")
	}
	if server.client != c {
		t.Error("New() client not set correctly")
	}
}

func TestTgMainServer_DeleteSession(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*store.Store)
		sessionID string
		wantErr   error
	}{
		{
			name:      "empty session id",
			setup:     func(s *store.Store) {},
			sessionID: "",
			wantErr:   custom.ErrSessionIDRequired,
		},
		{
			name:      "session not found",
			setup:     func(s *store.Store) {},
			sessionID: "non-existing-session",
			wantErr:   custom.ErrSessionNotFound,
		},
		{
			name: "delete existing session",
			setup: func(s *store.Store) {
				ses := session.New(func() {}, "existing-session")
				s.Add(ses)
			},
			sessionID: "existing-session",
			wantErr:   nil,
		},
		{
			name: "delete authorized session",
			setup: func(s *store.Store) {
				ses := session.New(func() {}, "auth-session")
				ses.Set(session.Auth)
				s.Add(ses)
			},
			sessionID: "auth-session",
			wantErr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.New()
			c := client.New(123, "hash")
			tt.setup(s)

			server := New(s, c)
			_, err := server.DeleteSession(context.Background(), &tg.DeleteSessionRequest{
				SessionId: &tt.sessionID,
			})

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("DeleteSession() error = nil, want %v", tt.wantErr)
					return
				}
				if status.Code(err) != status.Code(tt.wantErr) {
					t.Errorf("DeleteSession() error code = %v, want %v", status.Code(err), status.Code(tt.wantErr))
				}
			} else {
				if err != nil {
					t.Errorf("DeleteSession() unexpected error = %v", err)
				}
				if _, ok := s.Get(tt.sessionID); ok {
					t.Error("DeleteSession() session still exists after delete")
				}
			}
		})
	}
}

func TestTgMainServer_SendMessage(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*store.Store)
		sessionID string
		peer      string
		text      string
		wantCode  codes.Code
	}{
		{
			name:      "empty session id",
			setup:     func(s *store.Store) {},
			sessionID: "",
			peer:      "@user",
			text:      "hello",
			wantCode:  codes.InvalidArgument,
		},
		{
			name:      "session not found",
			setup:     func(s *store.Store) {},
			sessionID: "non-existing",
			peer:      "@user",
			text:      "hello",
			wantCode:  codes.NotFound,
		},
		{
			name: "session not authorized",
			setup: func(s *store.Store) {
				ses := session.New(func() {}, "unauth-session")
				s.Add(ses)
			},
			sessionID: "unauth-session",
			peer:      "@user",
			text:      "hello",
			wantCode:  codes.FailedPrecondition,
		},
		{
			name: "authorized but no client",
			setup: func(s *store.Store) {
				ses := session.New(func() {}, "no-client-session")
				ses.Set(session.Auth)
				s.Add(ses)
			},
			sessionID: "no-client-session",
			peer:      "@user",
			text:      "hello",
			wantCode:  codes.FailedPrecondition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.New()
			c := client.New(123, "hash")
			tt.setup(s)

			server := New(s, c)
			_, err := server.SendMessage(context.Background(), &tg.SendMessageRequest{
				SessionId: &tt.sessionID,
				Peer:      &tt.peer,
				Text:      &tt.text,
			})

			if err == nil {
				t.Error("SendMessage() expected error, got nil")
				return
			}

			if got := status.Code(err); got != tt.wantCode {
				t.Errorf("SendMessage() error code = %v, want %v", got, tt.wantCode)
			}
		})
	}
}

func TestTgMainServer_SubscribeMessages_Validation(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*store.Store)
		sessionID string
		wantCode  codes.Code
	}{
		{
			name:      "empty session id",
			setup:     func(s *store.Store) {},
			sessionID: "",
			wantCode:  codes.InvalidArgument,
		},
		{
			name:      "session not found",
			setup:     func(s *store.Store) {},
			sessionID: "non-existing",
			wantCode:  codes.NotFound,
		},
		{
			name: "session not authorized",
			setup: func(s *store.Store) {
				ses := session.New(func() {}, "unauth-session")
				s.Add(ses)
			},
			sessionID: "unauth-session",
			wantCode:  codes.FailedPrecondition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.New()
			c := client.New(123, "hash")
			tt.setup(s)

			server := New(s, c)

			mockStream := &mockSubscribeStream{
				ctx: context.Background(),
			}

			err := server.SubscribeMessages(&tg.SubscribeMessagesRequest{
				SessionId: &tt.sessionID,
			}, mockStream)

			if err == nil {
				t.Error("SubscribeMessages() expected error, got nil")
				return
			}

			if got := status.Code(err); got != tt.wantCode {
				t.Errorf("SubscribeMessages() error code = %v, want %v", got, tt.wantCode)
			}
		})
	}
}

type mockSubscribeStream struct {
	tg.TelegramService_SubscribeMessagesServer
	ctx      context.Context
	messages []*tg.MessageUpdate
}

func (m *mockSubscribeStream) Send(msg *tg.MessageUpdate) error {
	m.messages = append(m.messages, msg)
	return nil
}

func (m *mockSubscribeStream) Context() context.Context {
	return m.ctx
}
