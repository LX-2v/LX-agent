package server

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func testConfig() Config {
	return Config{MaxFileBytes: 1024, MaxDecodedBytes: 2048, StoreBytes: 4096}
}

func TestNewRejectsNonPositiveByteLimits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config Config
	}{
		{name: "file", config: Config{MaxDecodedBytes: 1, StoreBytes: 1}},
		{name: "decoded", config: Config{MaxFileBytes: 1, StoreBytes: 1}},
		{name: "store", config: Config{MaxFileBytes: 1, MaxDecodedBytes: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.config, slog.New(slog.NewTextHandler(io.Discard, nil))); err == nil {
				t.Fatal("New expected error")
			}
		})
	}
}

func TestNewRejectsInvalidLeoxyOrigins(t *testing.T) {
	for _, origin := range []string{
		"ftp://localhost",
		"http://user:pass@localhost",
		"http://localhost/path",
		"http://localhost?token=x",
		"http://localhost#fragment",
	} {
		t.Run(origin, func(t *testing.T) {
			config := testConfig()
			config.LeoxyPprofURL = origin
			if _, err := New(config, slog.New(slog.NewTextHandler(io.Discard, nil))); err == nil {
				t.Fatalf("New accepted invalid origin %q", origin)
			}
		})
	}
}

func TestCaptureLeoxyRejectsInvalidInputsBeforeRequest(t *testing.T) {
	s, err := New(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.captureLeoxy(context.Background(), nil, CaptureInput{Kind: "heap"}); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unconfigured source error = %v", err)
	}

	config := testConfig()
	config.LeoxyPprofURL = "http://127.0.0.1:1"
	s, err = New(config, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input CaptureInput
		want  string
	}{
		{input: CaptureInput{Kind: "cmdline"}, want: "unsupported"},
		{input: CaptureInput{Kind: "profile", Seconds: 61}, want: "between 1 and 60"},
		{input: CaptureInput{Kind: "heap", Seconds: 1}, want: "only valid for profile"},
	} {
		if _, _, err := s.captureLeoxy(context.Background(), nil, tc.input); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("captureLeoxy(%+v) error = %v, want %q", tc.input, err, tc.want)
		}
	}
}
