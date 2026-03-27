package store

import (
	"pact_go/internal/session"
	"sync"
)

type Store struct {
	mu       sync.RWMutex
	sessions map[string]*session.Session
}

func New() *Store {
	return &Store{
		sessions: make(map[string]*session.Session),
	}
}

func (s *Store) Add(ses *session.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[ses.ID()] = ses
}

func (s *Store) Get(id string) (*session.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ses, ok := s.sessions[id]
	return ses, ok
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
}
