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
	"runtime/debug"
)

// callOutcome is what one call into the provider returned. A call that
// panicked has a [panicError] as its error.
type callOutcome[T any] struct {
	err   error
	value T
}

// call runs operation in its own goroutine and returns its value, waiting for
// it under ctx. If ctx has already ended, operation is not started. If ctx
// ends while operation runs, call returns without waiting, and the goroutine
// is left to finish on its own. An error from operation is returned as it is.
//
// The following errors may be expected:
//   - [context.Canceled]: ctx was cancelled before operation started, or
//     before its outcome was received.
//   - [context.DeadlineExceeded]: ctx's deadline passed before operation
//     started, or before its outcome was received.
//   - [panicError]: operation panicked. It matches [ErrProviderPanicked], and
//     is returned even when ctx has ended by the time it is received.
func call[T any](
	ctx context.Context,
	operation func(context.Context) (T, error),
) (T, error) {
	var zero T
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}

	outcomes := make(chan callOutcome[T], 1)
	runOperation := func(
		ctx context.Context,
		operation func(context.Context) (T, error),
		outcomes chan<- callOutcome[T],
	) {
		outcomes <- invoke(ctx, operation)
	}
	go runOperation(ctx, operation, outcomes)

	select {
	case outcome := <-outcomes:
		return outcome.result(ctx)
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}

// invoke calls operation and returns its value and error as an outcome. A
// panic in operation is recovered. Otherwise the outcome's error is the
// operation's own.
//
// The following errors may be expected in the outcome:
//   - [panicError]: operation panicked. It holds the panic's value and stack,
//     and matches [ErrProviderPanicked].
func invoke[T any](
	ctx context.Context,
	operation func(context.Context) (T, error),
) (outcome callOutcome[T]) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		outcome = callOutcome[T]{
			err: panicError{
				stack: debug.Stack(),
				value: recovered,
			},
		}
	}()

	value, err := operation(ctx)
	return callOutcome[T]{err: err, value: value}
}

// result returns the value or error the call returns for this outcome. If ctx
// has ended, its error is returned instead of the outcome, unless the outcome
// is a panic. Otherwise the outcome's own error or value is returned.
//
// The following errors may be expected:
//   - [context.Canceled]: ctx was cancelled, and the outcome is not a panic.
//   - [context.DeadlineExceeded]: ctx's deadline has passed, and the outcome
//     is not a panic.
//   - [panicError]: the outcome is a panic.
func (o callOutcome[T]) result(ctx context.Context) (T, error) {
	var zero T
	if errors.Is(o.err, ErrProviderPanicked) {
		return zero, o.err
	}

	if ctx.Err() != nil {
		return zero, ctx.Err()
	}

	if o.err != nil {
		return zero, o.err
	}
	return o.value, nil
}
