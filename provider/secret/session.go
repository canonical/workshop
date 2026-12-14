// Copyright (c) 2026 Canonical Ltd
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License version 3 as
// published by the Free Software Foundation.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <http://www.gnu.org/licenses/>.

package secret

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Session runs one provider: it describes the provider, validates selectors
// through it, and closes it. A provider's tests can use a session to call the
// provider as the framework does.
//
// A session is used by one goroutine at a time. A call into the provider that
// the session stopped waiting for, because its context ended, may still be
// running when the next call begins. A panic in such a call is neither
// returned nor logged.
//
// Once an operation returns an error matching [ErrProviderPanicked], the
// provider's state cannot be trusted. The caller should close the session
// and make no further calls; the behaviour of further calls is undefined.
type Session struct {
	// closeLimit bounds the wait for the provider's Close.
	closeLimit time.Duration

	// logger receives the framework's diagnostic records.
	logger *slog.Logger

	// provider is the provider the session calls.
	provider Provider
}

// sessionConfig supplies what a session depends on besides its provider.
type sessionConfig struct {
	// closeLimit bounds the wait for the provider's Close.
	closeLimit time.Duration

	// logger receives the framework's diagnostic records.
	logger *slog.Logger
}

const (
	// defaultCloseLimit is how long Close waits for the provider's Close. A
	// provider can be stuck in a call it cannot leave, so the wait is
	// bounded. The design proposes 1 second, assuming that Workshop waits
	// longer than that between asking a provider to stop and killing it.
	defaultCloseLimit = time.Second
)

// NewSession returns a session that calls provider, which must not be nil.
// The session's diagnostic records are discarded.
//
// The caller must call [Session.Close] when it has finished with the
// session.
func NewSession(provider Provider) *Session {
	config := sessionConfig{
		closeLimit: defaultCloseLimit,
		logger:     slog.New(slog.DiscardHandler),
	}
	return newSession(provider, config)
}

// newSession returns a session that calls provider and uses config.
func newSession(provider Provider, config sessionConfig) *Session {
	return &Session{
		closeLimit: config.closeLimit,
		logger:     config.logger,
		provider:   provider,
	}
}

// Close closes the session and its provider. It calls the provider's Close,
// without waiting for calls the session stopped waiting for, and waits a
// bounded time for it. The provider's Close is given the values of ctx, but
// not its deadline or cancellation.
//
// Close returns the error from the provider's Close, wrapped with context.
// Call Close once. The behaviour of the session after Close, including a
// second Close, is undefined.
//
// The following errors may be expected:
//   - [context.DeadlineExceeded]: the provider's Close did not return within
//     the bound.
//   - [ErrProviderPanicked]: the provider's Close panicked.
func (s *Session) Close(ctx context.Context) error {
	closeCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		s.closeLimit,
	)
	defer cancel()

	closeProvider := func(ctx context.Context) (struct{}, error) {
		return struct{}{}, s.provider.Close(ctx)
	}
	_, err := call(closeCtx, closeProvider)
	err = s.logPanic(ctx, err)
	if err != nil {
		return fmt.Errorf("closing provider: %w", err)
	}
	return nil
}

// logPanic returns err. When err reports a panic, it first logs the panic's
// value and stack with ctx.
func (s *Session) logPanic(ctx context.Context, err error) error {
	panicErr, ok := errors.AsType[panicError](err)
	if !ok {
		return err
	}

	s.logger.LogAttrs(
		ctx,
		slog.LevelError,
		"recovered panic in provider call",
		slog.String(logKeyPanic, fmt.Sprint(panicErr.value)),
		slog.String(logKeyStack, string(panicErr.stack)),
	)
	return err
}
