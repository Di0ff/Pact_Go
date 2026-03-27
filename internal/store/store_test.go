package store

import (
	"context"
	"pact_go/internal/session"
	"sync"
	"testing"
)

func TestStore_Add(t *testing.T) {
	tests := []struct {
		name      string
		sessionID string
	}{
		{
			name:      "add single session",
			sessionID: "session-1",
		},
		{
			name:      "add session with uuid",
			sessionID: "550e8400-e29b-41d4-a716-446655440000",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			ses := session.New(func() {}, tt.sessionID)
			s.Add(ses)

			got, ok := s.Get(tt.sessionID)
			if !ok {
				t.Errorf("Add() session not found after add")
			}
			if got.ID() != tt.sessionID {
				t.Errorf("Add() got ID = %v, want %v", got.ID(), tt.sessionID)
			}
		})
	}
}

func TestStore_Add_Multiple(t *testing.T) {
	s := New()
	ids := []string{"ses-1", "ses-2", "ses-3"}

	for _, id := range ids {
		ses := session.New(func() {}, id)
		s.Add(ses)
	}

	for _, id := range ids {
		if _, ok := s.Get(id); !ok {
			t.Errorf("session %s not found", id)
		}
	}
}

func TestStore_Get(t *testing.T) {
	ses := session.New(func() {}, "existing-session")

	tests := []struct {
		name   string
		setup  func(*Store)
		id     string
		wantOk bool
		wantID string
	}{
		{
			name: "get existing session",
			setup: func(s *Store) {
				s.Add(ses)
			},
			id:     "existing-session",
			wantOk: true,
			wantID: "existing-session",
		},
		{
			name:   "get non-existing session",
			setup:  func(s *Store) {},
			id:     "non-existing",
			wantOk: false,
			wantID: "",
		},
		{
			name: "get with empty id",
			setup: func(s *Store) {
				s.Add(ses)
			},
			id:     "",
			wantOk: false,
			wantID: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			tt.setup(s)

			got, ok := s.Get(tt.id)
			if ok != tt.wantOk {
				t.Errorf("Get() ok = %v, want %v", ok, tt.wantOk)
			}
			if ok && got.ID() != tt.wantID {
				t.Errorf("Get() ID = %v, want %v", got.ID(), tt.wantID)
			}
		})
	}
}

func TestStore_Delete(t *testing.T) {
	tests := []struct {
		name      string
		sessionID string
		deleteID  string
		wantExist bool
	}{
		{
			name:      "delete existing session",
			sessionID: "to-delete",
			deleteID:  "to-delete",
			wantExist: false,
		},
		{
			name:      "delete non-existing session",
			sessionID: "existing",
			deleteID:  "non-existing",
			wantExist: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			ses := session.New(func() {}, tt.sessionID)
			s.Add(ses)

			s.Delete(tt.deleteID)

			_, ok := s.Get(tt.sessionID)
			if ok != tt.wantExist {
				t.Errorf("Delete() session exists = %v, want %v", ok, tt.wantExist)
			}
		})
	}
}

func TestStore_Concurrent(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	n := 100

	wg.Add(n)
	for i := range n {
		go func(i int) {
			defer wg.Done()
			_, cancel := context.WithCancel(context.Background())
			ses := session.New(cancel, string(rune('a'+i%26))+string(rune('0'+i)))
			s.Add(ses)
		}(i)
	}
	wg.Wait()

	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			s.Get("a0")
		}()
	}
	wg.Wait()

	wg.Add(n)
	for i := range n {
		go func(i int) {
			defer wg.Done()
			s.Delete(string(rune('a'+i%26)) + string(rune('0'+i)))
		}(i)
	}
	wg.Wait()
}
