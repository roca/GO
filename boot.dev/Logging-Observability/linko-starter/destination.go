package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

func checkDestination(targetURL string) error {
	resp, err := http.DefaultClient.Get(targetURL)
	if err != nil {
		return fmt.Errorf("destination unreachable: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("destination returned status %d", resp.StatusCode)
	}
	return nil
}

func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			spyWriter := &spyResponseWriter{ResponseWriter: w}
			spyReader := &spyReadCloser{ReadCloser: r.Body}
			next.ServeHTTP(spyWriter, r)

			var attrs []slog.Attr

			attrs = append(attrs, slog.Attr{Key: "method", Value: slog.StringValue(r.Method)})
			attrs = append(attrs, slog.Attr{Key: "path", Value: slog.StringValue(r.URL.Path)})
			attrs = append(attrs, slog.Attr{Key: "client_ip", Value: slog.StringValue(r.RemoteAddr)})
			attrs = append(attrs, slog.Attr{Key: "duration", Value: slog.DurationValue(time.Since(start))})
			attrs = append(attrs, slog.Attr{Key: "request_body_bytes", Value: slog.IntValue(spyReader.bytesRead)})
			attrs = append(attrs, slog.Attr{Key: "response_status", Value: slog.IntValue(spyWriter.statusCode)})
			attrs = append(attrs, slog.Attr{Key: "response_body_bytes", Value: slog.IntValue(spyWriter.bytesWritten)})

			logger.Info(
				"",
				slog.GroupAttrs("Served request", attrs...),
			)
		})
	}
}
