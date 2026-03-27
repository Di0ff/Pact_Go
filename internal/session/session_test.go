package session

import (
	"context"
	"sync"
	"testing"

	"github.com/gotd/td/tg"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		uuid string
	}{
		{
			name: "create with simple id",
			uuid: "test-session-1",
		},
		{
			name: "create with uuid",
			uuid: "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name: "create with empty id",
			uuid: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cancel := context.WithCancel(context.Background())
			got := New(cancel, tt.uuid)

			if got == nil {
				t.Fatal("New() returned nil")
			}
			if got.ID() != tt.uuid {
				t.Errorf("New() ID = %v, want %v", got.ID(), tt.uuid)
			}
			if got.Get() != Create {
				t.Errorf("New() status = %v, want %v", got.Get(), Create)
			}
			if got.QRChan() == nil {
				t.Error("New() QRChan is nil")
			}
			if got.MCh() == nil {
				t.Error("New() MCh is nil")
			}
		})
	}
}

func TestSession_GetSet(t *testing.T) {
	tests := []struct {
		name   string
		status Status
	}{
		{"set Create", Create},
		{"set Auth", Auth},
		{"set Close", Close},
		{"set Error", Error},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(func() {}, "test")
			s.Set(tt.status)

			if got := s.Get(); got != tt.status {
				t.Errorf("Get() = %v, want %v", got, tt.status)
			}
		})
	}
}

func TestSession_StatusTransitions(t *testing.T) {
	s := New(func() {}, "test")

	if s.Get() != Create {
		t.Errorf("initial status = %v, want Create", s.Get())
	}

	s.Set(Auth)
	if s.Get() != Auth {
		t.Errorf("after Set(Auth) = %v, want Auth", s.Get())
	}

	s.Set(Close)
	if s.Get() != Close {
		t.Errorf("after Set(Close) = %v, want Close", s.Get())
	}
}

func TestSession_Close(t *testing.T) {
	t.Run("close with cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		s := New(cancel, "test")

		s.Close()

		select {
		case <-ctx.Done():
		default:
			t.Error("Close() did not cancel context")
		}

		if s.Get() != Close {
			t.Errorf("Close() status = %v, want Close", s.Get())
		}
	})

	t.Run("close with nil cancel", func(t *testing.T) {
		s := New(nil, "test")
		s.Close()

		if s.Get() != Close {
			t.Errorf("Close() status = %v, want Close", s.Get())
		}
	})
}

func TestSession_Client(t *testing.T) {
	t.Run("get nil client", func(t *testing.T) {
		s := New(func() {}, "test")

		if got := s.GetClient(); got != nil {
			t.Errorf("GetClient() = %v, want nil", got)
		}
	})

	t.Run("set and get client", func(t *testing.T) {
		s := New(func() {}, "test")
		client := &tg.Client{}

		s.SetClient(client)

		if got := s.GetClient(); got != client {
			t.Errorf("GetClient() = %v, want %v", got, client)
		}
	})

	t.Run("overwrite client", func(t *testing.T) {
		s := New(func() {}, "test")
		client1 := &tg.Client{}
		client2 := &tg.Client{}

		s.SetClient(client1)
		s.SetClient(client2)

		if got := s.GetClient(); got != client2 {
			t.Errorf("GetClient() = %v, want %v", got, client2)
		}
	})
}

func TestSession_Channels(t *testing.T) {
	s := New(func() {}, "test")

	t.Run("QRChan buffer", func(t *testing.T) {
		if cap(s.QRChan()) != 1 {
			t.Errorf("QRChan cap = %d, want 1", cap(s.QRChan()))
		}
	})

	t.Run("MCh buffer", func(t *testing.T) {
		if cap(s.MCh()) != 100 {
			t.Errorf("MCh cap = %d, want 100", cap(s.MCh()))
		}
	})

	t.Run("send message", func(t *testing.T) {
		msg := &Message{
			ID:        123,
			Creator:   "user",
			Text:      "hello",
			Timestamp: 1234567890,
		}

		s.MCh() <- msg

		got := <-s.MCh()
		if got.ID != msg.ID || got.Text != msg.Text {
			t.Errorf("MCh message = %v, want %v", got, msg)
		}
	})
}

func TestSession_Concurrent(t *testing.T) {
	s := New(func() {}, "test")
	var wg sync.WaitGroup
	n := 100

	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			s.Set(Auth)
			_ = s.Get()
		}()
	}
	wg.Wait()

	wg.Add(n * 2)
	for range n {
		go func() {
			defer wg.Done()
			s.SetClient(&tg.Client{})
		}()
		go func() {
			defer wg.Done()
			_ = s.GetClient()
		}()
	}
	wg.Wait()
}
