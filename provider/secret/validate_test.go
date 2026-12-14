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

	"github.com/canonical/workshop/provider/secret/wire"
)

// validateSuite tests validating selectors through a session.
type validateSuite struct{}

var _ = check.Suite(&validateSuite{})

// validateRequest returns a complete validate request, stopping the test
// through f if its selector cannot be made.
func validateRequest(f fatalReporter) ValidateRequest {
	selector, err := MakeSelector(map[string]any{"vault": "Development"})
	if err != nil {
		f.Fatalf("making selector: %v", err)
	}

	return ValidateRequest{
		Context: RequestContext{
			ProjectID:  "42424242",
			Slot:       "registry-token",
			Workshop:   "dev",
			WorkshopID: "c0ffee",
		},
		ID:       "7f3a9c",
		Selector: selector,
	}
}

// TestValidateReturnsTimedOutWhenProviderIgnoresDeadline checks that validating
// returns context.DeadlineExceeded at the deadline, without waiting for a
// Validate that does not return.
func TestValidateReturnsTimedOutWhenProviderIgnoresDeadline(t *testing.T) {
	test := func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			t.Context(),
			time.Millisecond,
		)
		defer cancel()

		provider := &stubProvider{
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
		defer session.Close(t.Context())

		_, err := session.Validate(ctx, validateRequest(t))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf(
				"Validate() error = %v, want %v",
				err,
				context.DeadlineExceeded,
			)
		}
	}
	synctest.Test(t, test)
}

// TestValidateAfterErrorCallsProvider checks that an error from Validate does
// not spend the session: the next request reaches the provider.
func (s *validateSuite) TestValidateAfterErrorCallsProvider(c *check.C) {
	validateErr := errors.New("vault is locked")
	calls := 0

	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			calls++
			return ValidationResult{}, validateErr
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.Equals, validateErr)

	_, err = session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.Equals, validateErr)
	c.Check(calls, check.Equals, 2)
}

// TestValidateAfterTimeoutCallsProvider checks that a timed out request does
// not stop the next request from reaching the provider: the deadline belonged
// to the earlier request.
func (s *validateSuite) TestValidateAfterTimeoutCallsProvider(c *check.C) {
	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			return MissingKey("item"), nil
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	_, err := session.Validate(ctx, validateRequest(c))
	c.Check(errors.Is(err, context.DeadlineExceeded), check.Equals, true)

	answer, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Key:             "item",
		Status:          wire.StatusMissing,
	})
}

// TestValidateDoesNotBeginAfterDeadline checks that validating makes no call
// into the provider when the deadline has already passed.
func (s *validateSuite) TestValidateDoesNotBeginAfterDeadline(c *check.C) {
	called := false

	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			called = true
			return ValidSelector(), nil
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	_, err := session.Validate(ctx, validateRequest(c))
	c.Check(errors.Is(err, context.DeadlineExceeded), check.Equals, true)
	c.Check(called, check.Equals, false)
}

// TestValidateErrorTakesPrecedenceOverResult checks that an error from
// Validate is returned even when a result is returned with it.
func (s *validateSuite) TestValidateErrorTakesPrecedenceOverResult(
	c *check.C,
) {
	validateErr := errors.New("vault is locked")

	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			return ValidSelector(), validateErr
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.Equals, validateErr)
}

// TestValidatePassesRequest checks that the provider receives the request as
// it was given.
func (s *validateSuite) TestValidatePassesRequest(c *check.C) {
	var received ValidateRequest

	provider := &stubProvider{
		validate: func(
			_ context.Context,
			req ValidateRequest,
		) (ValidationResult, error) {
			received = req
			return ValidSelector(), nil
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.IsNil)
	c.Check(received, check.DeepEquals, validateRequest(c))
}

// TestValidateReturnsAnswer checks that validating returns the provider's
// result in its wire representation.
func (s *validateSuite) TestValidateReturnsAnswer(c *check.C) {
	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			return MissingKey("item"), nil
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	answer, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Key:             "item",
		Status:          wire.StatusMissing,
	})
}

// TestValidateReturnsPanic checks that a panic in Validate returns
// ErrProviderPanicked.
func (s *validateSuite) TestValidateReturnsPanic(c *check.C) {
	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			panic("validate exploded")
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(errors.Is(err, ErrProviderPanicked), check.Equals, true)
}

// TestValidateReturnsUnknownStatusForZeroResult checks that the zero result
// returned without an error is an error.
func (s *validateSuite) TestValidateReturnsUnknownStatusForZeroResult(
	c *check.C,
) {
	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			return ValidationResult{}, nil
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(errors.Is(err, errUnknownValidationStatus), check.Equals, true)
}

// TestValidateReturnsValidateError checks that an error from Validate is
// returned as it is.
func (s *validateSuite) TestValidateReturnsValidateError(c *check.C) {
	validateErr := errors.New("vault is locked")

	provider := &stubProvider{
		validate: func(
			context.Context,
			ValidateRequest,
		) (ValidationResult, error) {
			return ValidationResult{}, validateErr
		},
	}

	session := NewSession(provider)
	defer session.Close(context.Background())

	_, err := session.Validate(context.Background(), validateRequest(c))
	c.Check(err, check.Equals, validateErr)
}
