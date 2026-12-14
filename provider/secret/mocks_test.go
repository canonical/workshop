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
	"log/slog"
)

// fatalReporter stops a test with a message. Both *check.C and *testing.T
// satisfy it, so fixtures can serve gocheck suites and synctest tests.
type fatalReporter interface {
	Fatalf(format string, args ...any)
}

// stubProvider is a provider whose methods call the functions the test sets.
// A method whose function is not set does the least it can: Close and
// Validate succeed, Keys returns no keys and Name returns "stub".
type stubProvider struct {
	close    func(context.Context) error
	keys     func(context.Context) (KeySet, error)
	name     func() string
	validate func(context.Context, ValidateRequest) (ValidationResult, error)
}

// Close calls the close function, or returns nil.
func (p *stubProvider) Close(ctx context.Context) error {
	if p.close == nil {
		return nil
	}
	return p.close(ctx)
}

// Keys calls the keys function, or returns no keys.
func (p *stubProvider) Keys(ctx context.Context) (KeySet, error) {
	if p.keys == nil {
		return KeySet{}, nil
	}
	return p.keys(ctx)
}

// Name calls the name function, or returns "stub".
func (p *stubProvider) Name() string {
	if p.name == nil {
		return "stub"
	}
	return p.name()
}

// testConfig returns the default session configuration with logger.
func testConfig(logger *slog.Logger) sessionConfig {
	return sessionConfig{
		closeLimit: defaultCloseLimit,
		logger:     logger,
	}
}

// Validate calls the validate function, or reports the selector valid.
func (p *stubProvider) Validate(
	ctx context.Context,
	req ValidateRequest,
) (ValidationResult, error) {
	if p.validate == nil {
		return ValidSelector(), nil
	}
	return p.validate(ctx, req)
}
