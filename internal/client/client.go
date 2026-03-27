package client

import (
	"context"
	"fmt"
	"pact_go/internal/session"
	"pact_go/pkg/logger"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/tg"
)

type Client struct {
	ID   int
	Hash string
}

func New(id int, hash string) *Client {
	return &Client{
		ID:   id,
		Hash: hash,
	}
}

func (c *Client) Start(ctx context.Context, s *session.Session) {
	go func() {
		dis := tg.NewUpdateDispatcher()
		logIn := qrlogin.OnLoginToken(dis)

		dis.OnNewMessage(func(ctx context.Context, e tg.Entities, u *tg.UpdateNewMessage) error {
			m, ok := u.Message.(*tg.Message)
			if !ok || m.Out {
				return nil
			}
			pUser, ok := m.PeerID.(*tg.PeerUser)
			if !ok {
				return nil
			}
			user, ok := e.Users[pUser.UserID]
			if !ok {
				return nil
			}
			creator := user.Username
			if creator == "" {
				creator = fmt.Sprintf("%d", user.ID)
			}

			select {
			case s.MCh() <- &session.Message{
				ID:        int64(m.ID),
				Creator:   creator,
				Text:      m.Message,
				Timestamp: int64(m.Date),
			}:
			default:
				logger.Zap.Warn("message dropped: channel full")
			}

			return nil
		})

		client := telegram.NewClient(c.ID, c.Hash, telegram.Options{
			UpdateHandler: dis,
		})

		if err := client.Run(ctx, func(ctx context.Context) error {
			qr := func(ctx context.Context, tk qrlogin.Token) error {
				select {
				case s.QRChan() <- tk:
				case <-ctx.Done():
					return ctx.Err()
				}
				return nil
			}

			_, err := client.QR().Auth(ctx, logIn, qr)
			if err != nil {
				return err
			}

			s.SetClient(client.API())
			s.Set(session.Auth)

			<-ctx.Done()
			return ctx.Err()
		}); err != nil {
			s.Set(session.Error)
		}
	}()
}
