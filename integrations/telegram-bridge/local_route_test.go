package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestValidateRoute(t *testing.T) {
	for _, id := range []string{"convert", "rename", "duplicates", "integrity", "textdiff", "docsearch", "notes", "manual"} {
		if got := validateRoute(" \n" + id + "\t"); got != id {
			t.Fatalf("%q: %q", id, got)
		}
	}
	for _, bad := range []string{"DELETE", "notes;rm -rf /", "https://example.org", "notes\nrename", "NOTES", "{\"tool\":\"notes\"}", "#notes", "notes\x00", "notes\x1b", "notes\u200b", "unknown", "none", ""} {
		if validateRoute(bad) != "manual" {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestClassifyLocalTask(t *testing.T) {
	calls := 0
	ask := func(_ context.Context, system, question string) (string, error) {
		calls++
		if system != routeSystem || question != "Найди слово в документе" {
			t.Fatal("unexpected prompt")
		}
		return "docsearch", nil
	}
	ctx := context.Background()
	got, err := classifyLocalTask(ctx, "Найди слово в документе", ask)
	if err != nil || got != "docsearch" || calls != 1 {
		t.Fatal(got, err, calls)
	}
	for _, q := range []string{"", " ", "\xff", "a\x00b", strings.Repeat("я", 301)} {
		got, err = classifyLocalTask(ctx, q, ask)
		if err != nil || got != "manual" || calls != 1 {
			t.Fatal(got, err, calls)
		}
	}
	fail := errors.New("model unavailable")
	got, err = classifyLocalTask(ctx, "test", func(context.Context, string, string) (string, error) { return "", fail })
	if got != "" || !errors.Is(err, fail) {
		t.Fatal(got, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = classifyLocalTask(cancelled, "test", ask); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
