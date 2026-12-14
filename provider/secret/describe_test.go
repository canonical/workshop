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

	"github.com/canonical/workshop/provider/secret/wire"
)

// describeSuite tests describing a provider through a session.
type describeSuite struct{}

var _ = check.Suite(&describeSuite{})

// TestDescribeDoesNotCallKeysAfterDeadline checks that once the deadline has
// passed during Name, describing makes no call to Keys.
func TestDescribeDoesNotCallKeysAfterDeadline(t *testing.T) {
	test := func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			t.Context(),
			time.Millisecond,
		)
		defer cancel()
		keysCalled := false

		provider := &stubProvider{
			keys: func(context.Context) (KeySet, error) {
				keysCalled = true
				return KeySet{}, nil
			},
			name: func() string {
				<-ctx.Done()
				return "stub"
			},
		}

		session := NewSession(provider)
		defer session.Close(t.Context())

		_, err := session.Describe(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf(
				"Describe() error = %v, want %v",
				err,
				context.DeadlineExceeded,
			)
		}
		if keysCalled {
			t.Error("Keys called after the deadline passed")
		}
	}
	synctest.Test(t, test)
}

// TestDescribeReturnsTimedOutWhenKeysIgnoresDeadline checks that describing
// returns context.DeadlineExceeded at the deadline, without waiting for a Keys
// that does not return.
func TestDescribeReturnsTimedOutWhenKeysIgnoresDeadline(t *testing.T) {
	test := func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			t.Context(),
			time.Millisecond,
		)
		defer cancel()

		provider := &stubProvider{
			// Keys ignores its deadline, as a stuck provider would, and
			// returns only when the test has ended.
			keys: func(context.Context) (KeySet, error) {
				<-t.Context().Done()
				return KeySet{}, nil
			},
		}

		session := NewSession(provider)
		defer session.Close(t.Context())

		_, err := session.Describe(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf(
				"Describe() error = %v, want %v",
				err,
				context.DeadlineExceeded,
			)
		}
	}
	synctest.Test(t, test)
}

// TestDescribeAfterTimeoutCallsProvider checks that a timed out call does not
// stop the next call from reaching the provider: the deadline belonged to the
// earlier call.
func (s *describeSuite) TestDescribeAfterTimeoutCallsProvider(c *check.C) {
	provider := &stubProvider{
		name: func() string {
			return "1password"
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	_, err := session.Describe(ctx)
	c.Check(errors.Is(err, context.DeadlineExceeded), check.Equals, true)

	description, err := session.Describe(context.Background())
	c.Check(err, check.IsNil)
	c.Check(description.Name, check.Equals, "1password")
}

// TestDescribeDoesNotBeginAfterDeadline checks that describing makes no call
// into the provider when the deadline has already passed.
func (s *describeSuite) TestDescribeDoesNotBeginAfterDeadline(c *check.C) {
	called := false

	provider := &stubProvider{
		name: func() string {
			called = true
			return "stub"
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	_, err := session.Describe(ctx)
	c.Check(errors.Is(err, context.DeadlineExceeded), check.Equals, true)
	c.Check(called, check.Equals, false)
}

// TestDescribeLogsPanic checks that a panic is logged at error with its value
// and stack under the record's fields.
func (s *describeSuite) TestDescribeLogsPanic(c *check.C) {
	provider := &stubProvider{
		name: func() string {
			panic("name exploded")
		},
	}

	logger, log := newRecordingLogger()
	session := newSession(provider, testConfig(logger))
	defer session.Close(context.Background())

	_, err := session.Describe(context.Background())
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)

	records := log.atLevel(slog.LevelError)
	c.Assert(records, check.HasLen, 1)

	panicValue, ok := records[0].value(logKeyPanic)
	c.Check(ok, check.Equals, true)
	c.Check(panicValue.String(), check.Equals, "name exploded")

	stack, ok := records[0].value(logKeyStack)
	c.Check(ok, check.Equals, true)
	c.Check(stack.String(), check.Not(check.Equals), "")
}

// TestDescribeReturnsDescription checks that describing returns the
// provider's name and keys, in their wire representation, with the contract
// version.
func (s *describeSuite) TestDescribeReturnsDescription(c *check.C) {
	provider := &stubProvider{
		keys: func(context.Context) (KeySet, error) {
			return KeySet{
				"account":    KeyTypeString,
				"parameters": KeyTypeMapStringString,
			}, nil
		},
		name: func() string {
			return "1password"
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	description, err := session.Describe(context.Background())
	c.Check(err, check.IsNil)
	c.Check(description, check.DeepEquals, wire.Description{
		ContractVersion: wire.ContractVersion,
		Keys: map[string]wire.KeyType{
			"account":    wire.KeyTypeString,
			"parameters": wire.KeyTypeMapStringString,
		},
		Name: "1password",
	})
}

// TestDescribeReturnsKeysError checks that an error from Keys is returned as
// it is.
func (s *describeSuite) TestDescribeReturnsKeysError(c *check.C) {
	keysErr := errors.New("invalid selector model")

	provider := &stubProvider{
		keys: func(context.Context) (KeySet, error) {
			return nil, keysErr
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Describe(context.Background())
	c.Check(err, check.Equals, keysErr)
}

// TestDescribeReturnsPanicForKeys checks that a panic in Keys returns
// ErrProviderPanicked.
func (s *describeSuite) TestDescribeReturnsPanicForKeys(c *check.C) {
	provider := &stubProvider{
		keys: func(context.Context) (KeySet, error) {
			panic("keys exploded")
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Describe(context.Background())
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)
}

// TestDescribeReturnsPanicForName checks that a panic in Name returns
// ErrProviderPanicked.
func (s *describeSuite) TestDescribeReturnsPanicForName(c *check.C) {
	provider := &stubProvider{
		name: func() string {
			panic("name exploded")
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Describe(context.Background())
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)
}

// TestDescribeReturnsUnknownKeyType checks that a key type with no wire
// representation is an error.
func (s *describeSuite) TestDescribeReturnsUnknownKeyType(c *check.C) {
	provider := &stubProvider{
		keys: func(context.Context) (KeySet, error) {
			return KeySet{"account": KeyTypeMapStringString + 1}, nil
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Describe(context.Background())
	c.Check(errors.Is(err, errUnknownKeyType), check.Equals, true)
}
