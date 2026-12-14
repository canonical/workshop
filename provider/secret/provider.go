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
)

// Provider is a secret provider, called by the framework.
//
// The framework may call a method while an earlier call it stopped waiting
// for, because that call's context ended, is still running.
type Provider interface {
	// Close releases what the provider holds. It is called once, after the
	// other calls have returned or the framework has stopped waiting for
	// them, and not at all if the process is killed. Its error is only
	// logged.
	Close(context.Context) error

	// Keys returns the selector keys the provider accepts and their types. An
	// error answers failed with the error's text, which Workshop records, so
	// it must not contain a secret.
	Keys(context.Context) (KeySet, error)

	// Name returns the provider's name.
	Name() string

	// Validate validates the shape of a selector. A selector the provider
	// rejects is a [ValidationResult], not an error. An error answers failed
	// with the error's text, which Workshop records, so it must not contain a
	// secret. An error takes precedence over the result.
	Validate(context.Context, ValidateRequest) (ValidationResult, error)
}
