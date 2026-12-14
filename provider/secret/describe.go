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
	"log/slog"

	"github.com/canonical/workshop/provider/secret/wire"
)

// Describe returns the provider's description: its name, its keys and the
// contract version. It waits for the provider unless ctx ends first, in which
// case it returns ctx's error without waiting. An error from Keys is
// returned as it is.
//
// The following errors may be expected:
//   - [context.Canceled]: ctx was cancelled before the provider answered.
//   - [context.DeadlineExceeded]: ctx's deadline passed before the provider
//     answered.
//   - [ErrProviderPanicked]: Name or Keys panicked.
func (s *Session) Describe(ctx context.Context) (wire.Description, error) {
	s.logger.DebugContext(ctx, "describe request received")

	name := func(context.Context) (string, error) {
		return s.provider.Name(), nil
	}
	providerName, err := call(ctx, name)
	if err != nil {
		return wire.Description{}, s.logPanic(ctx, err)
	}
	s.logger.DebugContext(
		ctx,
		"provider name received",
		slog.String("provider-name", providerName),
	)

	keys := func(ctx context.Context) (KeySet, error) {
		return s.provider.Keys(ctx)
	}
	providerKeys, err := call(ctx, keys)
	if err != nil {
		return wire.Description{}, s.logPanic(ctx, err)
	}
	s.logger.DebugContext(
		ctx,
		"provider keys received",
	)

	translated, err := providerKeys.wireKeySet()
	if err != nil {
		return wire.Description{}, fmt.Errorf(
			"translating provider key set to wire type: %w",
			err,
		)
	}

	description := wire.Description{
		ContractVersion: wire.ContractVersion,
		Keys:            translated,
		Name:            providerName,
	}
	return description, nil
}
