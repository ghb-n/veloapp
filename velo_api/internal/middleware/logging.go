package middleware

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UnaryServerLoggingInterceptor logs one line per unary RPC: method, status
// code and duration. It never logs request payloads, so tokens and passwords
// stay out of the logs. Internal errors are logged with their cause; the
// client still only sees the generic status message.
func UnaryServerLoggingInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err)
		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.String("code", code.String()),
			zap.Duration("duration", time.Since(start)),
		}
		switch {
		case code == codes.OK:
			logger.Debug("grpc request", fields...)
		case code == codes.Internal || code == codes.Unknown || code == codes.DataLoss:
			fields = append(fields, zap.Error(err))
			logger.Error("grpc request failed", fields...)
		default:
			logger.Info("grpc request rejected", fields...)
		}
		return resp, err
	}
}
