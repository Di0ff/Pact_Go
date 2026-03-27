package errors

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrSessionIDRequired = status.Error(codes.InvalidArgument, "session id required")
	ErrSessionNotFound   = status.Error(codes.NotFound, "session not found")
	ErrSessionNotAuth    = status.Error(codes.FailedPrecondition, "session not authorized")
	ErrClientNotInit     = status.Error(codes.FailedPrecondition, "client not initialized")
	ErrUserNotFound      = status.Error(codes.NotFound, "user not found")
	ErrInvalidUserType   = status.Error(codes.Internal, "invalid user type")
	ErrFailedResolveUser = status.Error(codes.NotFound, "failed to resolve username")
	ErrFailedSendMessage = status.Error(codes.Internal, "failed to send message")
	ErrFailedGenerateQR  = status.Error(codes.Internal, "failed to generate qr code")
)
