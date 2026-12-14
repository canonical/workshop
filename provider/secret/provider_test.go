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

	"gopkg.in/check.v1"
)

// modelProvider is a provider written as the framework intends, with its
// keys derived from a selector model. Its other methods do nothing.
type modelProvider struct{}

// providerSuite tests the provider interface as a provider author uses it.
type providerSuite struct{}

var _ = check.Suite(&providerSuite{})

// Close has nothing to release.
func (modelProvider) Close(context.Context) error {
	return nil
}

// Keys derives the provider's keys from its selector model.
func (modelProvider) Keys(context.Context) (KeySet, error) {
	return KeysOf[optionalSelector]()
}

// Name returns the provider's name.
func (modelProvider) Name() string {
	return "model"
}

// Validate reports every selector valid.
func (modelProvider) Validate(
	context.Context,
	ValidateRequest,
) (ValidationResult, error) {
	return ValidSelector(), nil
}

// TestModelProviderImplementsProvider checks that a provider written as the
// framework intends satisfies Provider.
func (s *providerSuite) TestModelProviderImplementsProvider(c *check.C) {
	var value any = modelProvider{}
	_, ok := value.(Provider)
	c.Check(ok, check.Equals, true)
}

// TestModelProviderKeysFromModel checks that a provider can return the key
// set KeysOf derives from its selector model directly from Keys.
func (s *providerSuite) TestModelProviderKeysFromModel(c *check.C) {
	var value any = modelProvider{}
	provider, ok := value.(Provider)
	c.Assert(ok, check.Equals, true)

	keys, err := provider.Keys(context.Background())
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"name":       KeyTypeString,
		"parameters": KeyTypeMapStringString,
	})
}
