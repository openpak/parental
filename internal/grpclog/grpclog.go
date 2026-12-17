// Package grpclog writes one slog line per gRPC unary call: method, code and
// duration. It never logs requests, responses, metadata or error messages.
//
// High-volume routine OK reads (GetProfile) are summarized once per minute instead
// of logged per call; slow calls and errors still log per call.
package grpclog

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var readCounts = map[string]*atomic.Int64{
	"/openpak.parental.v1.Parental/GetProfile": {},
}

var summaryOnce sync.Once

func summarise() {
	for range time.Tick(time.Minute) {
		for method, c := range readCounts {
			if n := c.Swap(0); n > 0 {
				slog.Info("grpc read summary", "method", method, "calls", n, "window_s", 60)
			}
		}
	}
}

// Unary is a grpc.UnaryServerInterceptor; put it first in the chain.
func Unary(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	if strings.HasPrefix(info.FullMethod, "/grpc.health.") {
		return h(ctx, req)
	}
	start := time.Now()
	resp, err := h(ctx, req)
	if c := readCounts[info.FullMethod]; err == nil && c != nil && time.Since(start) < time.Second {
		summaryOnce.Do(func() { go summarise() })
		c.Add(1)
		return resp, nil
	}
	slog.Info("grpc", "method", info.FullMethod, "code", status.Code(err).String(),
		"ms", time.Since(start).Milliseconds())
	return resp, err
}
