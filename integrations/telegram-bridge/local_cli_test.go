package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestLocalCLI(t *testing.T) {
	ctx := context.Background()
	models := func(context.Context) ([]string, error) { return []string{"qwen:4b", "test:latest"}, nil }
	for _, tc := range []struct {
		name      string
		args      []string
		input     string
		want      string
		wantCalls int
		wantErr   bool
	}{
		{"models", []string{"models"}, "", "qwen:4b\ntest:latest\n", 0, false},
		{"russian", []string{"ask", "qwen:4b"}, " Привет 🌍\n", "Привет 🌍\n", 1, false},
		{"max", []string{"ask", "qwen:4b"}, strings.Repeat("🌍", 4000), strings.Repeat("🌍", 4000) + "\n", 1, false},
		{"overflow", []string{"ask", "qwen:4b"}, strings.Repeat("я", 4001), "", 0, true},
		{"byte overflow", []string{"ask", "qwen:4b"}, strings.Repeat("🌍", 4001), "", 0, true},
		{"empty", []string{"ask", "qwen:4b"}, " \n", "", 0, true},
		{"nul", []string{"ask", "qwen:4b"}, "a\x00b", "", 0, true},
		{"invalid UTF8", []string{"ask", "qwen:4b"}, "\xff", "", 0, true},
		{"unknown model", []string{"ask", "remote:cloud"}, "hi", "", 0, true},
		{"extra args", []string{"models", "x"}, "", "", 0, true},
		{"missing model", []string{"ask"}, "hi", "", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			calls := 0
			err := runLocalCLI(ctx, tc.args, strings.NewReader(tc.input), &out, models, func(_ context.Context, name, question string) (string, error) {
				calls++
				if name != "qwen:4b" {
					t.Fatalf("unexpected model %q", name)
				}
				return question, nil
			})
			if (err != nil) != tc.wantErr || calls != tc.wantCalls || out.String() != tc.want {
				t.Fatalf("err=%v calls=%d output length=%d", err, calls, out.Len())
			}
		})
	}
}

func TestLocalCLIFailures(t *testing.T) {
	fail := errors.New("mock failure")
	models := func(context.Context) ([]string, error) { return []string{"m"}, nil }
	ask := func(context.Context, string, string) (string, error) { return "", fail }
	args := []string{"ask", "m"}
	if err := runLocalCLI(context.Background(), args, strings.NewReader("x"), io.Discard, models, ask); !errors.Is(err, fail) {
		t.Fatal(err)
	}
	if err := runLocalCLI(context.Background(), args, strings.NewReader("x"), io.Discard, func(context.Context) ([]string, error) { return nil, fail }, ask); !errors.Is(err, fail) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runLocalCLI(ctx, args, strings.NewReader("x"), io.Discard, models, ask); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestLocalCLIBlockedInputAndTerminal(t *testing.T) {
	models := func(context.Context) ([]string, error) { return []string{"m"}, nil }
	ask := func(context.Context, string, string) (string, error) {
		return "\x1b]52;c;secret\x07\nПривет\tмир", nil
	}
	var out bytes.Buffer
	args := []string{"ask", "m"}
	if err := runLocalCLI(context.Background(), args, strings.NewReader("x"), &out, models, ask); err != nil {
		t.Fatal(err)
	}
	if out.String() != "�]52;c;secret�\nПривет\tмир\n" {
		t.Fatalf("unsafe output: %q", out.String())
	}
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runLocalCLI(ctx, args, reader, io.Discard, models, ask) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked input did not cancel")
	}
}
