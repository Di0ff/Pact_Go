package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/png"
	"math/rand/v2"
	tg "pact_go/gen"
	"pact_go/internal/client"
	"pact_go/internal/session"
	"pact_go/internal/store"
	custom "pact_go/pkg/errors"
	"pact_go/pkg/logger"
	"strings"

	"github.com/google/uuid"
	tgApi "github.com/gotd/td/tg"
	"go.uber.org/zap"
	"rsc.io/qr"
)

type TgMainServer struct {
	tg.UnimplementedTelegramServiceServer
	store  *store.Store
	client *client.Client
}

func New(store *store.Store, client *client.Client) *TgMainServer {
	return &TgMainServer{store: store, client: client}
}

func (tgms *TgMainServer) CreateSession(ctx context.Context, _ *tg.CreateSessionRequest) (*tg.CreateSessionResponse, error) {
	id := uuid.NewString()
	sCtx, cancel := context.WithCancel(context.Background())
	ses := session.New(cancel, id)
	tgms.store.Add(ses)
	tgms.client.Start(sCtx, ses)

	clean := func() {
		cancel()
		tgms.store.Delete(id)
	}

	select {
	case temp := <-ses.QRChan():
		img, err := temp.Image(qr.M)
		if err != nil {
			clean()
			return nil, custom.ErrFailedGenerateQR
		}

		buf := new(bytes.Buffer)
		if err = png.Encode(buf, img); err != nil {
			clean()
			return nil, custom.ErrFailedGenerateQR
		}

		qrC := base64.StdEncoding.EncodeToString(buf.Bytes())

		logger.Zap.Info("session created", zap.String("id", id))
		return &tg.CreateSessionResponse{
			SessionId: &id,
			QrCode:    &qrC,
		}, nil

	case <-ctx.Done():
		clean()
		return nil, ctx.Err()

	case <-sCtx.Done():
		tgms.store.Delete(id)
		return nil, custom.ErrFailedGenerateQR
	}
}

func (tgms *TgMainServer) DeleteSession(ctx context.Context, r *tg.DeleteSessionRequest) (*tg.DeleteSessionResponse, error) {
	if r.GetSessionId() == "" {
		return nil, custom.ErrSessionIDRequired
	}

	ses, ok := tgms.store.Get(r.GetSessionId())
	if !ok {
		return nil, custom.ErrSessionNotFound
	}

	if ses.Get() == session.Auth {
		cl := ses.GetClient()
		if cl != nil {
			_, _ = cl.AuthLogOut(ctx)
		}
	}

	ses.Close()
	tgms.store.Delete(r.GetSessionId())

	logger.Zap.Info("session deleted", zap.String("id", r.GetSessionId()))
	return &tg.DeleteSessionResponse{}, nil
}

func (tgms *TgMainServer) SendMessage(ctx context.Context, r *tg.SendMessageRequest) (*tg.SendMessageResponse, error) {
	if r.GetSessionId() == "" {
		return nil, custom.ErrSessionIDRequired
	}

	ses, ok := tgms.store.Get(r.GetSessionId())
	if !ok {
		return nil, custom.ErrSessionNotFound
	}

	if ses.Get() != session.Auth {
		return nil, custom.ErrSessionNotAuth
	}

	cl := ses.GetClient()
	if cl == nil {
		return nil, custom.ErrClientNotInit
	}

	rl, err := cl.ContactsResolveUsername(ctx, &tgApi.ContactsResolveUsernameRequest{
		Username: strings.TrimPrefix(r.GetPeer(), "@"),
	})
	if err != nil {
		return nil, custom.ErrFailedResolveUser
	}

	if len(rl.Users) == 0 {
		return nil, custom.ErrUserNotFound
	}

	ur, ok := rl.Users[0].(*tgApi.User)
	if !ok {
		return nil, custom.ErrInvalidUserType
	}

	pr := &tgApi.InputPeerUser{
		UserID:     ur.ID,
		AccessHash: ur.AccessHash,
	}

	up, err := cl.MessagesSendMessage(ctx, &tgApi.MessagesSendMessageRequest{
		Peer:     pr,
		Message:  r.GetText(),
		RandomID: rand.Int64(),
	})
	if err != nil {
		return nil, custom.ErrFailedSendMessage
	}

	var id int64
	switch temp := up.(type) {
	case *tgApi.Updates:
		for _, v := range temp.Updates {
			if msg, ok := v.(*tgApi.UpdateMessageID); ok {
				id = int64(msg.ID)
				break
			}
		}
	case *tgApi.UpdateShortSentMessage:
		id = int64(temp.ID)
	}

	logger.Zap.Info("message sent", zap.String("session", r.GetSessionId()), zap.Int64("msg_id", id))
	return &tg.SendMessageResponse{MessageId: &id}, nil
}

func (tgms *TgMainServer) SubscribeMessages(r *tg.SubscribeMessagesRequest, s tg.TelegramService_SubscribeMessagesServer) error {
	if r.GetSessionId() == "" {
		return custom.ErrSessionIDRequired
	}

	ses, ok := tgms.store.Get(r.GetSessionId())
	if !ok {
		return custom.ErrSessionNotFound
	}

	if ses.Get() != session.Auth {
		return custom.ErrSessionNotAuth
	}

	ctx := s.Context()

	logger.Zap.Info("client subscribed", zap.String("session", r.GetSessionId()))
	for {
		select {
		case msg := <-ses.MCh():
			err := s.Send(&tg.MessageUpdate{
				MessageId: &msg.ID,
				From:      &msg.Creator,
				Text:      &msg.Text,
				Timestamp: &msg.Timestamp,
			})
			if err != nil {
				return err
			}

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
