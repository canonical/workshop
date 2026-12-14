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
	"gopkg.in/check.v1"

	"github.com/canonical/workshop/provider/secret/wire"
)

// validationSuite tests validation results and their answers.
type validationSuite struct{}

var _ = check.Suite(&validationSuite{})

// TestAnswerMalformed checks that a malformed result answers malformed,
// naming its key and carrying its explanation.
func (s *validationSuite) TestAnswerMalformed(c *check.C) {
	result := ValidationResult{
		explanation: "must be an item name or a 26 character item ID",
		key:         "item",
		status:      statusMalformed,
	}

	answer, err := result.answer()
	c.Assert(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Explanation:     "must be an item name or a 26 character item ID",
		Key:             "item",
		Status:          wire.StatusMalformed,
	})
}

// TestAnswerMalformedWithoutExplanation checks that a malformed result with
// no explanation answers without one.
func (s *validationSuite) TestAnswerMalformedWithoutExplanation(c *check.C) {
	result := ValidationResult{
		key:    "item",
		status: statusMalformed,
	}

	answer, err := result.answer()
	c.Assert(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Key:             "item",
		Status:          wire.StatusMalformed,
	})
}

// TestAnswerMissing checks that a missing result answers missing, naming its
// key.
func (s *validationSuite) TestAnswerMissing(c *check.C) {
	result := ValidationResult{
		key:    "item",
		status: statusMissing,
	}

	answer, err := result.answer()
	c.Assert(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Key:             "item",
		Status:          wire.StatusMissing,
	})
}

// TestAnswerNotAllowed checks that a not-allowed result answers not-allowed,
// naming its key and carrying its explanation.
func (s *validationSuite) TestAnswerNotAllowed(c *check.C) {
	result := ValidationResult{
		explanation: `cannot be used with "vault"`,
		key:         "secret-ref",
		status:      statusNotAllowed,
	}

	answer, err := result.answer()
	c.Assert(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Explanation:     `cannot be used with "vault"`,
		Key:             "secret-ref",
		Status:          wire.StatusNotAllowed,
	})
}

// TestAnswerNotAllowedWithoutExplanation checks that a not-allowed result
// with no explanation answers without one.
func (s *validationSuite) TestAnswerNotAllowedWithoutExplanation(c *check.C) {
	result := ValidationResult{
		key:    "secret-ref",
		status: statusNotAllowed,
	}

	answer, err := result.answer()
	c.Assert(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Key:             "secret-ref",
		Status:          wire.StatusNotAllowed,
	})
}

// TestAnswerUnknownStatus checks that a result whose status no constructor
// gives has no answer, because it says nothing the framework can send.
func (s *validationSuite) TestAnswerUnknownStatus(c *check.C) {
	result := ValidationResult{
		key:    "item",
		status: statusMalformed + 1,
	}

	_, err := result.answer()
	assertErrorIs(c, err, errUnknownValidationStatus)
}

// TestAnswerValid checks that a valid result answers valid, with no key or
// explanation.
func (s *validationSuite) TestAnswerValid(c *check.C) {
	result := ValidationResult{status: statusValid}

	answer, err := result.answer()
	c.Assert(err, check.IsNil)
	c.Check(answer, check.Equals, wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Status:          wire.StatusValid,
	})
}

// TestAnswerZeroResult checks that the zero result has no answer, because
// no constructor built it and it says nothing the framework can send.
func (s *validationSuite) TestAnswerZeroResult(c *check.C) {
	var result ValidationResult

	_, err := result.answer()
	assertErrorIs(c, err, errUnknownValidationStatus)
}

// TestKeyNotAllowed checks that KeyNotAllowed builds a not-allowed result for
// its key, holding its explanation as given.
func (s *validationSuite) TestKeyNotAllowed(c *check.C) {
	result := KeyNotAllowed("secret-ref", `cannot be used with "vault"`)

	c.Check(result, check.Equals, ValidationResult{
		explanation: `cannot be used with "vault"`,
		key:         "secret-ref",
		status:      statusNotAllowed,
	})
}

// TestMalformedKey checks that MalformedKey builds a malformed result for its
// key, holding its explanation as given.
func (s *validationSuite) TestMalformedKey(c *check.C) {
	result := MalformedKey(
		"item",
		"must be an item name or a 26 character item ID",
	)

	c.Check(result, check.Equals, ValidationResult{
		explanation: "must be an item name or a 26 character item ID",
		key:         "item",
		status:      statusMalformed,
	})
}

// TestMissingKey checks that MissingKey builds a missing result for its key,
// with no explanation.
func (s *validationSuite) TestMissingKey(c *check.C) {
	result := MissingKey("item")

	c.Check(result, check.Equals, ValidationResult{
		key:    "item",
		status: statusMissing,
	})
}

// TestResultsDifferByKeyOrExplanation checks that results with the same
// status but a different key or explanation do not compare equal.
func (s *validationSuite) TestResultsDifferByKeyOrExplanation(c *check.C) {
	c.Check(MissingKey("item") == MissingKey("vault"), check.Equals, false)
	c.Check(
		MalformedKey("item", "first") == MalformedKey("item", "second"),
		check.Equals,
		false,
	)
}

// TestResultsDifferByStatus checks that results with the same key and
// explanation but different statuses do not compare equal.
func (s *validationSuite) TestResultsDifferByStatus(c *check.C) {
	c.Check(
		KeyNotAllowed("item", "explanation") ==
			MalformedKey("item", "explanation"),
		check.Equals,
		false,
	)
	c.Check(
		MissingKey("item") == KeyNotAllowed("item", ""),
		check.Equals,
		false,
	)
	c.Check(ValidSelector() == ValidationResult{}, check.Equals, false)
}

// TestResultsEqualWhenBuiltAlike checks that a provider's test can compare
// a result with the one it expects: results built the same way compare equal.
func (s *validationSuite) TestResultsEqualWhenBuiltAlike(c *check.C) {
	c.Check(ValidSelector(), check.Equals, ValidSelector())
	c.Check(MissingKey("item"), check.Equals, MissingKey("item"))
	c.Check(
		KeyNotAllowed("secret-ref", "explanation"),
		check.Equals,
		KeyNotAllowed("secret-ref", "explanation"),
	)
	c.Check(
		MalformedKey("item", "explanation"),
		check.Equals,
		MalformedKey("item", "explanation"),
	)
}

// TestValidSelector checks that ValidSelector builds a valid result, with no
// key or explanation.
func (s *validationSuite) TestValidSelector(c *check.C) {
	result := ValidSelector()

	c.Check(result, check.Equals, ValidationResult{status: statusValid})
}
