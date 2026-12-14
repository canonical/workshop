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
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"gopkg.in/check.v1"
)

// sessionKey is the type of a context key the tests set on the context given
// to Close.
type sessionKey struct{}

// sessionSuite tests how a session closes its provider.
type sessionSuite struct{}

var _ = check.Suite(&sessionSuite{})

// TestCloseClosesProviderDuringOutstandingCall checks that Close closes the
// provider while a call the session stopped waiting for has not returned.
func TestCloseClosesProviderDuringOutstandingCall(t *testing.T) {
	test := func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			t.Context(),
			time.Millisecond,
		)
		defer cancel()
		closed := make(chan struct{})

		provider := &stubProvider{
			close: func(context.Context) error {
				close(closed)
				return nil
			},
			// Validate ignores its deadline, as a stuck provider would, and
			// returns only when the test has ended.
			validate: func(
				context.Context,
				ValidateRequest,
			) (ValidationResult, error) {
				<-t.Context().Done()
				return ValidSelector(), nil
			},
		}

		session := NewSession(provider)

		_, err := session.Validate(ctx, validateRequest(t))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf(
				"Validate() error = %v, want %v",
				err,
				context.DeadlineExceeded,
			)
		}

		err = session.Close(t.Context())
		if err != nil {
			t.Errorf("Close() error = %v, want nil", err)
		}
		select {
		case <-closed:
		default:
			t.Error("provider not closed while a call was outstanding")
		}
	}
	synctest.Test(t, test)
}

// TestCloseReturnsTimedOutForStuckProviderClose checks that Close stops
// waiting for a provider's Close that does not return, and reports it.
func TestCloseReturnsTimedOutForStuckProviderClose(t *testing.T) {
	test := func(t *testing.T) {
		provider := &stubProvider{
			// Close ignores its deadline, as a stuck provider would, and
			// returns only when the test has ended.
			close: func(context.Context) error {
				<-t.Context().Done()
				return nil
			},
		}

		session := NewSession(provider)

		err := session.Close(t.Context())
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf(
				"Close() error = %v, want %v",
				err,
				context.DeadlineExceeded,
			)
		}
	}
	synctest.Test(t, test)
}

// TestCloseClosesProvider checks that closing a session closes its provider
// once.
func (s *sessionSuite) TestCloseClosesProvider(c *check.C) {
	calls := 0

	provider := &stubProvider{
		close: func(context.Context) error {
			calls++
			return nil
		},
	}

	session := NewSession(provider)

	err := session.Close(context.Background())
	c.Check(err, check.IsNil)
	c.Check(calls, check.Equals, 1)
}

// TestCloseContextKeepsValues checks that the provider's Close is given the
// values of the context given to Close.
func (s *sessionSuite) TestCloseContextKeepsValues(c *check.C) {
	var value any

	provider := &stubProvider{
		close: func(ctx context.Context) error {
			value = ctx.Value(sessionKey{})
			return nil
		},
	}

	session := NewSession(provider)

	ctx := context.WithValue(context.Background(), sessionKey{}, "value")

	err := session.Close(ctx)
	c.Check(err, check.IsNil)
	c.Check(value, check.Equals, "value")
}

// TestCloseContextOutlivesGivenContext checks that the provider's Close is
// not given the expired deadline of the context given to Close.
func (s *sessionSuite) TestCloseContextOutlivesGivenContext(c *check.C) {
	var closeErr error

	provider := &stubProvider{
		close: func(ctx context.Context) error {
			closeErr = ctx.Err()
			return nil
		},
	}

	session := NewSession(provider)

	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	err := session.Close(ctx)
	c.Check(err, check.IsNil)
	c.Check(closeErr, check.IsNil)
}

// TestCloseLogsPanic checks that a panic in the provider's Close is logged at
// error with its value and stack.
func (s *sessionSuite) TestCloseLogsPanic(c *check.C) {
	provider := &stubProvider{
		close: func(context.Context) error {
			panic("close exploded")
		},
	}

	logger, log := newRecordingLogger()
	session := newSession(provider, testConfig(logger))

	err := session.Close(context.Background())
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)

	records := log.atLevel(slog.LevelError)
	c.Assert(records, check.HasLen, 1)

	panicValue, ok := records[0].value(logKeyPanic)
	c.Check(ok, check.Equals, true)
	c.Check(panicValue.String(), check.Equals, "close exploded")

	stack, ok := records[0].value(logKeyStack)
	c.Check(ok, check.Equals, true)
	c.Check(stack.String(), check.Not(check.Equals), "")
}

// TestCloseReturnsPanic checks that Close reports a panic in the provider's
// Close.
func (s *sessionSuite) TestCloseReturnsPanic(c *check.C) {
	provider := &stubProvider{
		close: func(context.Context) error {
			panic("close exploded")
		},
	}

	session := NewSession(provider)

	err := session.Close(context.Background())
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)
}

// TestCloseReturnsProviderCloseError checks that Close returns the error
// from the provider's Close.
func (s *sessionSuite) TestCloseReturnsProviderCloseError(c *check.C) {
	closeErr := errors.New("helper did not stop")

	provider := &stubProvider{
		close: func(context.Context) error {
			return closeErr
		},
	}

	session := NewSession(provider)

	err := session.Close(context.Background())
	c.Check(errors.Is(err, closeErr), check.Equals, true)
}
