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
	"fmt"

	"github.com/canonical/workshop/provider/secret/wire"
)

// Validate returns the answer to req from the provider's validation result:
// valid, or one key that is missing, not allowed or malformed. It waits for
// the provider unless ctx ends first, in which case it returns ctx's error
// without waiting. An error from the provider's Validate is returned as it
// is, and takes precedence over its result.
//
// The following errors may be expected:
//   - [context.Canceled]: ctx was cancelled before the provider answered.
//   - [context.DeadlineExceeded]: ctx's deadline passed before the provider
//     answered.
//   - [ErrProviderPanicked]: the provider's Validate panicked.
func (s *Session) Validate(
	ctx context.Context,
	req ValidateRequest,
) (wire.ValidateAnswer, error) {
	validate := func(ctx context.Context) (ValidationResult, error) {
		return s.provider.Validate(ctx, req)
	}
	result, err := call(ctx, validate)
	if err != nil {
		return wire.ValidateAnswer{}, s.logPanic(ctx, err)
	}

	answer, err := result.answer()
	if err != nil {
		return wire.ValidateAnswer{}, fmt.Errorf(
			"translating validation result: %w",
			err,
		)
	}
	return answer, nil
}
