package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const localQuestionLimit = 4000

// Never pass model-controlled terminal escape codes to the terminal.
func safeTerminalText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return '\uFFFD'
		}
		return r
	}, s)
}

// runLocalCLI is independent of Telegram. Input is a bounded UTF-8 prompt read
// from stdin; no history, files, shell commands or model downloads are implicit.
func runLocalCLI(ctx context.Context, args []string, in io.Reader, out io.Writer,
	models func(context.Context) ([]string, error),
	ask func(context.Context, string, string) (string, error)) error {
	if len(args) == 1 && args[0] == "models" {
		list, err := models(ctx)
		if err != nil {
			return err
		}
		for _, name := range list {
			if _, err := fmt.Fprintln(out, name); err != nil {
				return err
			}
		}
		return nil
	}
	if len(args) != 2 || args[0] != "ask" || strings.TrimSpace(args[1]) != args[1] || args[1] == "" {
		return errors.New("usage: local models | local ask MODEL (UTF-8 question on stdin)")
	}
	const maxBytes = localQuestionLimit * utf8.UTFMax
	type readResult struct {
		data []byte
		err  error
	}
	// The CLI can exit on Ctrl+C even if a pipe producer never closes stdin.
	// The buffered channel lets the reader finish without blocking on delivery.
	read := make(chan readResult, 1)
	go func() {
		data, err := io.ReadAll(io.LimitReader(in, maxBytes+1))
		read <- readResult{data, err}
	}()
	var data []byte
	var err error
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result := <-read:
		data, err = result.data, result.err
	}
	if err != nil {
		return fmt.Errorf("read question: %w", err)
	}
	if len(data) > maxBytes || !utf8.Valid(data) {
		return errors.New("question must be valid UTF-8 and at most 4000 characters")
	}
	question := strings.TrimSpace(string(data))
	if question == "" || strings.ContainsRune(question, 0) || utf8.RuneCountInString(question) > localQuestionLimit {
		return errors.New("question must contain 1–4000 characters without NUL")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	list, err := models(ctx)
	if err != nil {
		return err
	}
	for _, name := range list {
		if name != args[1] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		answer, err := ask(ctx, name, question)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, safeTerminalText(answer))
		return err
	}
	return errors.New("model not in the local allowlist; run local models")
}
