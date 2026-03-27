package session

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/tg"
)

type Status int32

const (
	Create Status = iota
	Auth
	Close
	Error
)

type Session struct {
	id     string
	ch     chan qrlogin.Token
	client *tg.Client
	mu     sync.RWMutex
	cancel context.CancelFunc
	status atomic.Int32
	mCh    chan *Message
}

type Message struct {
	ID        int64
	Creator   string
	Text      string
	Timestamp int64
}

func New(cancel context.CancelFunc, uuid string) *Session {
	s := &Session{
		id:     uuid,
		ch:     make(chan qrlogin.Token, 1),
		cancel: cancel,
		mCh:    make(chan *Message, 100),
	}

	s.status.Store(int32(Create))

	return s
}

func (s *Session) ID() string {
	return s.id
}

func (s *Session) Get() Status {
	return Status(s.status.Load())
}

func (s *Session) Set(st Status) {
	s.status.Store(int32(st))
}

func (s *Session) Close() {
	if s.cancel != nil {
		s.cancel()
	}
	s.Set(Close)
}

func (s *Session) QRChan() chan qrlogin.Token {
	return s.ch
}

func (s *Session) GetClient() *tg.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.client
}

func (s *Session) SetClient(client *tg.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.client = client
}

func (s *Session) MCh() chan *Message {
	return s.mCh
}
