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
	"testing"
	"testing/synctest"
	"time"

	"gopkg.in/check.v1"
)

// callSuite tests running an operation under a context, and what a call
// returns for its outcome.
type callSuite struct{}

var _ = check.Suite(&callSuite{})

// TestCallReturnsCancelledWhenOperationIgnoresIt checks that call returns
// context.Canceled when its context is cancelled, without waiting for an
// operation that does not return.
func TestCallReturnsCancelledWhenOperationIgnoresIt(t *testing.T) {
	test := func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		// operation cancels its call, then ignores the cancellation, as a
		// stuck provider would, and returns only when the test has ended.
		operation := func(context.Context) (string, error) {
			cancel()
			<-t.Context().Done()
			return "value", nil
		}

		_, err := call(ctx, operation)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("call() error = %v, want %v", err, context.Canceled)
		}
	}
	synctest.Test(t, test)
}

// TestCallReturnsDeadlineWhenOperationIgnoresIt checks that call returns
// context.DeadlineExceeded at the deadline, without waiting for an operation
// that does not return.
func TestCallReturnsDeadlineWhenOperationIgnoresIt(t *testing.T) {
	test := func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			t.Context(),
			time.Millisecond,
		)
		defer cancel()

		// operation ignores its deadline, as a stuck provider would, and
		// returns only when the test has ended.
		operation := func(context.Context) (string, error) {
			<-t.Context().Done()
			return "value", nil
		}

		_, err := call(ctx, operation)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf(
				"call() error = %v, want %v",
				err,
				context.DeadlineExceeded,
			)
		}
	}
	synctest.Test(t, test)
}

// TestCallDoesNotStartAfterContextEnded checks that call does not start the
// operation when its context has already ended, and returns the context's
// error.
func (s *callSuite) TestCallDoesNotStartAfterContextEnded(c *check.C) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()
	started := false

	operation := func(context.Context) (string, error) {
		started = true
		return "value", nil
	}

	_, err := call(ctx, operation)
	c.Check(errors.Is(err, context.DeadlineExceeded), check.Equals, true)
	c.Check(started, check.Equals, false)
}

// TestCallReturnsOperationError checks that call returns the operation's
// error as it is.
func (s *callSuite) TestCallReturnsOperationError(c *check.C) {
	operationErr := errors.New("vault is locked")

	operation := func(context.Context) (string, error) {
		return "", operationErr
	}

	_, err := call(context.Background(), operation)
	c.Check(err, check.Equals, operationErr)
}

// TestCallReturnsPanic checks that a panic in the operation is recovered and
// returned as a panicError holding the panic's value and stack.
func (s *callSuite) TestCallReturnsPanic(c *check.C) {
	operation := func(context.Context) (string, error) {
		panic("operation exploded")
	}

	_, err := call(context.Background(), operation)
	panicErr, ok := errors.AsType[panicError](err)
	c.Check(ok, check.Equals, true)
	c.Check(panicErr.value, check.Equals, "operation exploded")
	c.Check(panicErr.stack, check.Not(check.HasLen), 0)
}

// TestCallReturnsValue checks that call returns the operation's value.
func (s *callSuite) TestCallReturnsValue(c *check.C) {
	operation := func(context.Context) (string, error) {
		return "value", nil
	}

	value, err := call(context.Background(), operation)
	c.Check(err, check.IsNil)
	c.Check(value, check.Equals, "value")
}

// TestResultReturnsContextErrorOverValue checks that once the context has
// ended, an outcome's value gives way to the context's error.
func (s *callSuite) TestResultReturnsContextErrorOverValue(c *check.C) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	outcome := callOutcome[string]{
		value: "value",
	}

	_, err := outcome.result(ctx)
	c.Check(errors.Is(err, context.DeadlineExceeded), check.Equals, true)
}

// TestResultReturnsOperationError checks that an outcome's error is
// returned as it is while the context has not ended.
func (s *callSuite) TestResultReturnsOperationError(c *check.C) {
	operationErr := errors.New("vault is locked")

	outcome := callOutcome[string]{
		err: operationErr,
	}

	_, err := outcome.result(context.Background())
	c.Check(err, check.Equals, operationErr)
}

// TestResultReturnsPanicAfterContextEnded checks that a panic outcome is
// returned even when the context has ended.
func (s *callSuite) TestResultReturnsPanicAfterContextEnded(c *check.C) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	outcome := callOutcome[string]{
		err: panicError{
			value: "operation exploded",
		},
	}

	_, err := outcome.result(ctx)
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)
}

// TestResultReturnsValue checks that an outcome's value is returned while
// the context has not ended.
func (s *callSuite) TestResultReturnsValue(c *check.C) {
	outcome := callOutcome[string]{
		value: "value",
	}

	value, err := outcome.result(context.Background())
	c.Check(err, check.IsNil)
	c.Check(value, check.Equals, "value")
}
