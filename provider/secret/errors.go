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
)

// constError is a string-backed error suitable for constant declarations.
type constError string

// panicError reports a panic recovered from a call into the provider. It
// matches [ErrProviderPanicked] with [errors.Is].
type panicError struct {
	// stack is the stack of the goroutine that panicked, captured where the
	// panic was recovered.
	stack []byte

	// value is the value the provider panicked with.
	value any
}

const (
	// ErrInvalidSelectorModel indicates that a struct cannot serve as a
	// selector model. A model is a struct whose tagged fields are strings or
	// maps of string to string, optionally wrapped in [SelectorValue], with
	// each key named once and no embedded pointers or unexported tagged
	// fields.
	ErrInvalidSelectorModel constError = "invalid selector model"

	// ErrProviderPanicked indicates that a call into the provider panicked.
	// An error from the panicking call wraps it and includes the panic's
	// value. Once a call has returned it, the provider's state cannot be
	// trusted: close the session and make no further calls.
	ErrProviderPanicked constError = "provider panicked"

	// ErrSelectorTypeMismatch indicates that a selector value does not have
	// the type its destination field represents.
	ErrSelectorTypeMismatch constError = "selector value has the wrong type"

	// errUnknownKeyType indicates that a key set holds a key type that has
	// no representation in the provider interface.
	errUnknownKeyType constError = "unknown key type"

	// errUnknownValidationStatus indicates that a validation result has a
	// status that no constructor gives, so the framework cannot answer for
	// it. The zero ValidationResult has such a status.
	errUnknownValidationStatus constError = "unknown validation status"

	// ErrUnsupportedSelectorValue indicates that a value is neither a string
	// nor a map of string to string, so it cannot be held in a selector.
	ErrUnsupportedSelectorValue constError = "unsupported selector value"
)

// Error returns the failure description.
func (e constError) Error() string {
	return string(e)
}

// Error describes the panic, including its value.
func (e panicError) Error() string {
	return fmt.Sprintf("%s: %v", ErrProviderPanicked, e.value)
}

// Unwrap returns [ErrProviderPanicked], so that every panic matches it.
func (panicError) Unwrap() error {
	return ErrProviderPanicked
}
