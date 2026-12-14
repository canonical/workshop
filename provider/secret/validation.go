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
	"fmt"

	"github.com/canonical/workshop/provider/secret/wire"
)

// ValidationResult is the result of a provider validating a selector: it is
// valid, or one named key is missing, not allowed or malformed.
//
// Build one with [ValidSelector], [MissingKey], [KeyNotAllowed] or
// [MalformedKey]. The zero value is not a result. Results built by those
// functions compare equal with == when they have the same status, key and
// explanation, so a provider's tests can compare a result with the one they
// expect.
type ValidationResult struct {
	// explanation is the provider's optional text for a key that is not
	// allowed or malformed. It is empty for the other statuses.
	explanation string

	// key names the key the result concerns. It is empty for a valid
	// selector.
	key string

	// status is the result's status. Its zero value means that no
	// constructor built the result.
	status validationStatus
}

// validationStatus identifies the status of a ValidationResult. Its zero
// value is no status, so that a zero ValidationResult can be told apart from
// every constructed one.
type validationStatus int

const (
	// statusValid means that the selector is valid.
	statusValid validationStatus = iota + 1

	// statusMissing means that a key the provider needs is absent.
	statusMissing

	// statusNotAllowed means that a key cannot be used in the selector.
	statusNotAllowed

	// statusMalformed means that a key's value is not in a form the
	// provider accepts.
	statusMalformed
)

// answer translates the result into the answer to a validate request.
//
// The following errors may be expected:
//   - [errUnknownValidationStatus]: the result's status is not one that a
//     constructor gives, as for the zero result. The result says nothing the
//     framework can answer for the provider.
func (r ValidationResult) answer() (wire.ValidateAnswer, error) {
	answer := wire.ValidateAnswer{
		ContractVersion: wire.ContractVersion,
		Explanation:     r.explanation,
		Key:             r.key,
	}

	switch r.status {
	case statusValid:
		answer.Status = wire.StatusValid
		return answer, nil

	case statusMissing:
		answer.Status = wire.StatusMissing
		return answer, nil

	case statusNotAllowed:
		answer.Status = wire.StatusNotAllowed
		return answer, nil

	case statusMalformed:
		answer.Status = wire.StatusMalformed
		return answer, nil
	}

	return wire.ValidateAnswer{}, fmt.Errorf(
		"%w: %d",
		errUnknownValidationStatus,
		r.status,
	)
}

// KeyNotAllowed reports that key cannot be used in the selector, for example
// because it excludes another key the slot gave. explanation is optional text
// in the provider's own words; an empty explanation is left out of the
// answer.
//
// The framework sends explanation as given. Workshop drops an explanation
// that is not a single line of valid UTF-8 without control characters, at
// most 1 kB long.
func KeyNotAllowed(key, explanation string) ValidationResult {
	return ValidationResult{
		explanation: explanation,
		key:         key,
		status:      statusNotAllowed,
	}
}

// MalformedKey reports that the value of key is not in a form the provider
// accepts. explanation is optional text in the provider's own words; an empty
// explanation is left out of the answer.
//
// The framework sends explanation as given. Workshop drops an explanation
// that is not a single line of valid UTF-8 without control characters, at
// most 1 kB long.
func MalformedKey(key, explanation string) ValidationResult {
	return ValidationResult{
		explanation: explanation,
		key:         key,
		status:      statusMalformed,
	}
}

// MissingKey reports that key, which the provider needs, is absent from the
// selector. The answer takes no explanation.
func MissingKey(key string) ValidationResult {
	return ValidationResult{
		key:    key,
		status: statusMissing,
	}
}

// ValidSelector reports that the selector is valid.
func ValidSelector() ValidationResult {
	return ValidationResult{status: statusValid}
}
