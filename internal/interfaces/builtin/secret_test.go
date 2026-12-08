// Copyright (c) 2026 Canonical Ltd
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License version 3 as
// published by the Free Software Foundation.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package builtin_test

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/check.v1"

	"github.com/canonical/workshop/internal/interfaces"
	"github.com/canonical/workshop/internal/interfaces/builtin"
	"github.com/canonical/workshop/internal/sdk"
	"github.com/canonical/workshop/internal/workshop"
)

// secretSuite tests the behaviour of the built-in secret interface.
type secretSuite struct {
	iface     interfaces.Interface
	projectId string
}

var _ = check.Suite(&secretSuite{
	iface: builtin.MustInterface("secret"),
})

func (s *secretSuite) SetUpSuite(c *check.C) {
	s.projectId = "42424242"
}

// TestAutoConnectDefersToPolicy checks that the secret interface's
// AutoConnect does not override policy: the denial of auto-connection
// for secrets is enforced solely by the interface's base declaration.
func (s *secretSuite) TestAutoConnectDefersToPolicy(c *check.C) {
	c.Check(s.iface.AutoConnect(nil, nil), check.Equals, true)
}

// TestInterfaces checks that the secret interface is registered as a
// builtin interface. Registration happens as a side effect of this
// package's init, so this test asserts that importing the package is
// enough for the secret interface to be available by name.
func (s *secretSuite) TestInterfaces(c *check.C) {
	registered := slices.ContainsFunc(
		builtin.Interfaces(), func(i interfaces.Interface) bool {
			return i.Name() == "secret"
		})
	c.Check(
		registered, check.Equals, true,
		check.Commentf("secret interface is not registered as a builtin interface"),
	)
}

// TestName checks that the interface name is correct.
func (s *secretSuite) TestName(c *check.C) {
	c.Check(s.iface.Name(), check.Equals, "secret")
}

// TestBeforePrepareSlotDefaultsCollection checks that a valid secret slot
// which omits the optional collection is normalized to use the default host
// keyring collection.
func (s *secretSuite) TestBeforePrepareSlotDefaultsCollection(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{
			"service":  "github",
			"username": "tlm",
		},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Assert(err, check.IsNil)
	c.Check(slot.Attrs["collection"], check.Equals, "default")
}

// TestBeforePrepareSlotKeepsCollection checks that an explicitly selected host
// keyring collection is accepted and preserved during slot preparation.
func (s *secretSuite) TestBeforePrepareSlotKeepsCollection(c *check.C) {
	slot := secretSlot(map[string]any{
		"collection": "non-default-test",
		"attributes": map[string]any{"service": "ollama"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Assert(err, check.IsNil)
	c.Check(slot.Attrs["collection"], check.Equals, "non-default-test")
}

// TestBeforePrepareSlotAcceptsExplicitKeyringProvider checks that a secret
// slot with provider set to the built-in keyring is accepted and validated
// just like a slot with no provider key.
func (s *secretSuite) TestBeforePrepareSlotAcceptsExplicitKeyringProvider(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   "keyring",
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Assert(err, check.IsNil)
	c.Check(slot.Attrs["collection"], check.Equals, "default")
}

// TestBeforePrepareSlotRejectsBlankProvider checks that a blank string value
// for the provider key is rejected by the general limits pass.
func (s *secretSuite) TestBeforePrepareSlotRejectsBlankProvider(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   " ",
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "provider" value cannot be empty`)
}

// TestBeforePrepareSlotRejectsEmptyProvider checks that an empty string
// provider value is rejected by the general limits pass.
func (s *secretSuite) TestBeforePrepareSlotRejectsEmptyProvider(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   "",
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "provider" value cannot be empty`)
}

// TestBeforePrepareSlotRejectsNonStringProvider checks that a non-string
// provider value is rejected by the general limits pass.
func (s *secretSuite) TestBeforePrepareSlotRejectsNonStringProvider(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   int64(42),
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "provider" must be a string or map, found number`)
}

// TestBeforePrepareSlotRejectsUnknownProvider checks that naming a provider
// other than keyring stops the launch and reports which provider is unknown.
func (s *secretSuite) TestBeforePrepareSlotRejectsUnknownProvider(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   "notknown",
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`validating provider: unknown provider "notknown"`)
}

// TestBeforePrepareSlotRejectsUnsupportedProvider checks that the builtin
// interface only accepts secret slots owned by the system SDK.
func (s *secretSuite) TestBeforePrepareSlotRejectsUnsupportedProvider(c *check.C) {
	slot := secretSlot(nil)
	slot.Sdk = &sdk.Info{Name: "producer", Type: sdk.Regular}

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `secret interface slots are only supported by the system SDK`)
}

// TestBeforePrepareSlotRejectsUnsupportedKeys checks that the secret schema
// does not silently accept unknown top-level slot keys.
func (s *secretSuite) TestBeforePrepareSlotRejectsUnsupportedKeys(c *check.C) {
	slot := secretSlot(map[string]any{"unknown": "value"})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `unsupported keys found in secret slot`)
}

// TestBeforePrepareSlotRequiresAttributes checks that every secret slot
// defines the keyring search attributes used to locate its secret.
func (s *secretSuite) TestBeforePrepareSlotRequiresAttributes(c *check.C) {
	slot := secretSlot(nil)

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `secret interface slot must contain "attributes"`)
}

// TestBeforePrepareSlotRequiresAttributesMap checks that keyring search
// attributes are represented as a mapping rather than a scalar value.
func (s *secretSuite) TestBeforePrepareSlotRequiresAttributesMap(c *check.C) {
	slot := secretSlot(map[string]any{"attributes": "service=github"})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `secret interface slot "attributes" must be a map`)
}

// TestBeforePrepareSlotRequiresAtLeastOneAttribute checks that a secret slot
// cannot perform an unconstrained keyring lookup.
func (s *secretSuite) TestBeforePrepareSlotRequiresAtLeastOneAttribute(c *check.C) {
	slot := secretSlot(map[string]any{"attributes": map[string]any{}})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `at least one attribute must be defined for a secret slot`)
}

// TestBeforePrepareSlotRequiresNamedAttributes checks that a blank map entry
// name in the keyring search attributes is rejected.
func (s *secretSuite) TestBeforePrepareSlotRequiresNamedAttributes(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{" ": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry name cannot be empty`)
}

// TestBeforePrepareSlotRequiresStringAttributeValues checks that a non-string
// map entry value in the keyring search attributes is rejected.
func (s *secretSuite) TestBeforePrepareSlotRequiresStringAttributeValues(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": int64(42)},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key "attributes" entry "service" must be a string, found number`)
}

// TestBeforePrepareSlotRequiresStringCollection checks that a non-string
// collection key is rejected.
func (s *secretSuite) TestBeforePrepareSlotRequiresStringCollection(c *check.C) {
	slot := secretSlot(map[string]any{
		"collection": int64(42),
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key "collection" must be a string or map, found number`)
}

// TestBeforePrepareSlotRequiresNonEmptyCollection checks that a blank
// collection key is rejected.
func (s *secretSuite) TestBeforePrepareSlotRequiresNonEmptyCollection(c *check.C) {
	slot := secretSlot(map[string]any{
		"collection": " ",
		"attributes": map[string]any{"service": "github"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key "collection" value cannot be empty`)
}

// TestMaintainConnectionUnchanged checks that a connection is kept while the
// slot's host keyring lookup is unchanged.
func (s *secretSuite) TestMaintainConnectionUnchanged(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github", "username": "tlm"},
		"collection": "login",
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github", "username": "tlm"},
		"collection": "login",
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, true)
}

// TestMaintainConnectionIgnoresPlugAttrs checks that the plug side, which
// carries no definition attributes, does not affect the decision.
func (s *secretSuite) TestMaintainConnectionIgnoresPlugAttrs(c *check.C) {
	plug := &sdk.PlugInfo{Attrs: map[string]any{"unused": "value"}}
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github"},
	}

	c.Check(s.iface.MaintainConnection(plug, nil, slot, old),
		check.Equals, true)
}

// TestMaintainConnectionAttributeValueChanged checks that a changed keyring
// search attribute drops the connection.
func (s *secretSuite) TestMaintainConnectionAttributeValueChanged(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "gitlab"},
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github"},
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, false)
}

// TestMaintainConnectionAttributeAdded checks that an added keyring search
// attribute drops the connection.
func (s *secretSuite) TestMaintainConnectionAttributeAdded(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github", "username": "tlm"},
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github"},
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, false)
}

// TestMaintainConnectionAttributeRemoved checks that a removed keyring search
// attribute drops the connection.
func (s *secretSuite) TestMaintainConnectionAttributeRemoved(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github", "username": "tlm"},
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, false)
}

// TestMaintainConnectionCollectionChanged checks that a changed keyring
// collection drops the connection.
func (s *secretSuite) TestMaintainConnectionCollectionChanged(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": "other",
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": "login",
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, false)
}

// TestMaintainConnectionMissingSnapshotChanged checks that an absent recorded
// snapshot against a populated slot counts as a change, and that the
// comparison is safe with a nil map.
func (s *secretSuite) TestMaintainConnectionMissingSnapshotChanged(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
	})

	c.Check(s.iface.MaintainConnection(nil, nil, slot, nil),
		check.Equals, false)
}

// TestMaintainConnectionMissingSnapshotUnchanged checks that absent snapshots
// on both sides compare equal, exercising the nil-map path without panicking.
func (s *secretSuite) TestMaintainConnectionMissingSnapshotUnchanged(c *check.C) {
	slot := secretSlot(nil)

	c.Check(s.iface.MaintainConnection(nil, nil, slot, nil),
		check.Equals, true)
}

// TestMaintainConnectionProviderAbsentAndKeyringEquivalent checks that an
// absent provider and an explicit keyring provider are treated as the same
// lookup, because both mean the host keyring.
func (s *secretSuite) TestMaintainConnectionProviderAbsentAndKeyringEquivalent(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   "keyring",
		"attributes": map[string]any{"service": "github"},
	})
	old := map[string]any{
		"attributes": map[string]any{"service": "github"},
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, true)
}

// TestMaintainConnectionProviderChanged checks that changing the provider
// from keyring to another name drops the connection, because the secret is
// now expected from a different source.
func (s *secretSuite) TestMaintainConnectionProviderChanged(c *check.C) {
	slot := secretSlot(map[string]any{
		"provider":   "notknown",
		"attributes": map[string]any{"service": "github"},
	})
	old := map[string]any{
		"provider":   "keyring",
		"attributes": map[string]any{"service": "github"},
	}

	c.Check(s.iface.MaintainConnection(nil, nil, slot, old),
		check.Equals, false)
}

// TestBeforePrepareSlotRejectsTooManyKeys checks that a secret slot with more
// than 16 top-level keys is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsTooManyKeys(c *check.C) {
	attrs := map[string]any{
		"attributes": map[string]any{"service": "github"},
	}
	for i := range 15 {
		attrs[fmt.Sprintf("key-%d", i)] = "value"
	}
	// 1 + 15 = 16, within limit. Add one more to exceed.
	attrs["extra"] = "overflow"
	slot := secretSlot(attrs)

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `slot has 17 keys, maximum is 16`)
}

// TestBeforePrepareSlotRejectsKeyNameTooLong checks that a key name longer than
// 256 characters is rejected, and that the displayed key is truncated.
func (s *secretSuite) TestBeforePrepareSlotRejectsKeyNameTooLong(c *check.C) {
	longKey := strings.Repeat("a", 257)
	slot := secretSlot(map[string]any{
		longKey: "value",
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "a{80}"… exceeds maximum length of 256 characters`)
}

// TestBeforePrepareSlotRejectsKeyNameWithControlChar checks that a key name
// containing a control character is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsKeyNameWithControlChar(c *check.C) {
	slot := secretSlot(map[string]any{
		"bad\x00key": "value",
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "bad\\x00key" contains control characters`)
}

// TestBeforePrepareSlotRejectsKeyNameEmpty checks that a blank key name is
// rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsKeyNameEmpty(c *check.C) {
	slot := secretSlot(map[string]any{
		" ": "value",
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key name cannot be empty`)
}

// TestBeforePrepareSlotRejectsStringValueTooLong checks that a string value
// longer than 512 characters is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsStringValueTooLong(c *check.C) {
	longValue := strings.Repeat("a", 513)
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": longValue,
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "collection" value exceeds maximum length of 512 characters`)
}

// TestBeforePrepareSlotRejectsStringValueWithControlChar checks that a string
// value containing a control character is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsStringValueWithControlChar(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": "bad\x01value",
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "collection" value contains control characters`)
}

// TestBeforePrepareSlotRejectsStringValueEmpty checks that a blank string
// value is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsStringValueEmpty(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": "  ",
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key "collection" value cannot be empty`)
}

// TestBeforePrepareSlotRejectsMapTooLarge checks that a map value with more
// than 16 entries is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsMapTooLarge(c *check.C) {
	attrs := make(map[string]any, 17)
	for i := range 17 {
		attrs[fmt.Sprintf("key-%d", i)] = "value"
	}
	slot := secretSlot(map[string]any{
		"attributes": attrs,
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" has 17 entries, maximum is 16`)
}

// TestBeforePrepareSlotRejectsMapEntryNameTooLong checks that a map entry
// name longer than 256 characters is rejected, and that the displayed
// entry name is truncated.
func (s *secretSuite) TestBeforePrepareSlotRejectsMapEntryNameTooLong(c *check.C) {
	longKey := strings.Repeat("a", 257)
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{longKey: "value"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "a{80}"… exceeds maximum length of 256 characters`)
}

// TestBeforePrepareSlotRejectsMapEntryValueTooLong checks that a map entry
// value longer than 512 characters is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsMapEntryValueTooLong(c *check.C) {
	longValue := strings.Repeat("a", 513)
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": longValue},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "service" value exceeds maximum length of 512 characters`)
}

// TestBeforePrepareSlotRejectsMapEntryValueWithControlChar checks that a map
// entry value containing a control character is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsMapEntryValueWithControlChar(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "bad\x01value"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "service" value contains control characters`)
}

// TestBeforePrepareSlotRejectsMapEntryValueEmpty checks that a blank map entry
// value is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsMapEntryValueEmpty(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "  "},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "service" value cannot be empty`)
}

// TestBeforePrepareSlotRejectsWrongValueType checks that a top-level key whose
// value is not a string or map is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsWrongValueType(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"enabled":    true,
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "enabled" must be a string or map, found bool`)
}

// TestBeforePrepareSlotRejectsListValue checks that a top-level key whose
// value is a list is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsListValue(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"items":      []any{"a", "b"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "items" must be a string or map, found list`)
}

// TestBeforePrepareSlotAcceptsSlotAtLimits checks that a secret slot whose
// entries sit exactly at the limits, including multi-byte text, is accepted
// and normalised.
func (s *secretSuite) TestBeforePrepareSlotAcceptsSlotAtLimits(c *check.C) {
	attributes := make(map[string]any, 16)
	for i := range 15 {
		attributes[fmt.Sprintf("key-%d", i)] = "value"
	}
	attributes[strings.Repeat("é", 256)] = strings.Repeat("é", 512)

	slot := secretSlot(map[string]any{"attributes": attributes})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Assert(err, check.IsNil)
	c.Check(slot.Attrs["collection"], check.Equals, "default")
}

// TestBeforePrepareSlotRejectsFloatValue checks that a top-level key whose
// value is a number is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsFloatValue(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"port":       float64(42),
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "port" must be a string or map, found number`)
}

// TestBeforePrepareSlotRejectsInvalidUTF8KeyName checks that a key name that
// is not valid UTF-8 is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsInvalidUTF8KeyName(c *check.C) {
	slot := secretSlot(map[string]any{"bad\xffkey": "value"})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key "bad\\xffkey" is not valid UTF-8`)
}

// TestBeforePrepareSlotRejectsInvalidUTF8StringValue checks that a string
// value that is not valid UTF-8 is rejected without exposing the value.
func (s *secretSuite) TestBeforePrepareSlotRejectsInvalidUTF8StringValue(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": "bad\xffvalue",
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches, `key "collection" value is not valid UTF-8`)
}

// TestBeforePrepareSlotRejectsMapEntryNameWithControlChar checks that a map
// entry name containing a control character is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsMapEntryNameWithControlChar(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"bad\x00name": "value"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "bad\\x00name" contains control characters`)
}

// TestBeforePrepareSlotRejectsMultibyteKeyNameTooLong checks that a key name
// whose Unicode character count exceeds the limit is rejected, and that the
// displayed name is truncated.
func (s *secretSuite) TestBeforePrepareSlotRejectsMultibyteKeyNameTooLong(c *check.C) {
	longKey := strings.Repeat("é", 257)
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{longKey: "value"},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "é{40}"… exceeds maximum length of 256 characters`)
}

// TestBeforePrepareSlotRejectsMultibyteStringValueTooLong checks that a string
// value whose Unicode character count exceeds the limit is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsMultibyteStringValueTooLong(c *check.C) {
	longValue := strings.Repeat("é", 513)
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{"service": "github"},
		"collection": longValue,
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "collection" value exceeds maximum length of 512 characters`)
}

// TestBeforePrepareSlotRejectsNestedMapEntryValue checks that a map entry
// whose value is itself a map is rejected.
func (s *secretSuite) TestBeforePrepareSlotRejectsNestedMapEntryValue(c *check.C) {
	slot := secretSlot(map[string]any{
		"attributes": map[string]any{
			"service": map[string]any{"nested": "value"},
		},
	})

	err := interfaces.BeforePrepareSlot(s.iface, slot)
	c.Check(err, check.ErrorMatches,
		`key "attributes" entry "service" must be a string, found map`)
}

// TestSanitizeRejectsSlotOverLimit checks that the full sanitisation error
// identifies the SDK, slot, and offending key without exposing the value.

func secretSlot(attrs map[string]any) *sdk.SlotInfo {
	return &sdk.SlotInfo{
		Sdk:       &sdk.Info{Name: "system", Type: sdk.System},
		Name:      "secret",
		Interface: "secret",
		Attrs:     attrs,
	}
}

func (s *secretSuite) TestSanitizeRejectsSlotOverLimit(c *check.C) {
	yaml := `name: system
type: system
base: ubuntu@22.04
slots:
 secret:
  interface: secret
  attributes:
   service: ` + strings.Repeat("s3cr3t", 100) + "\n"

	_, err := sdk.ReadSdkInfo(
		[]byte(yaml), s.projectId, "ws", nil, func(info *sdk.Info) error {
			return builtin.Sanitize(info, workshop.RuntimeLXDContainer)
		})

	c.Assert(err, check.NotNil)
	c.Check(err, check.ErrorMatches,
		`"system" SDK has bad slots: secret \(key "attributes" entry "service" value exceeds maximum length of 512 characters\)`)
	c.Check(err.Error(), check.Not(check.Matches), "s3cr3t")
}

func (s *secretSuite) TestSecretPlugSupportsAllRuntimes(c *check.C) {
	yaml := `name: consumer
base: ubuntu@22.04
plugs:
 secret:
  interface: secret
`
	for _, runtime := range []workshop.Runtime{workshop.RuntimeLXDContainer, workshop.RuntimeLXDVM} {
		info, warning := checkCompatible(c, yaml, s.projectId, "ws", runtime)
		c.Check(info.Plugs["secret"], check.NotNil)
		c.Check(warning, check.IsNil)
	}
}

func (s *secretSuite) TestSecretSlotSupportsAllRuntimes(c *check.C) {
	yaml := `name: system
type: system
base: ubuntu@22.04
slots:
 secret:
  interface: secret
  attributes:
   service: github
`
	for _, runtime := range []workshop.Runtime{workshop.RuntimeLXDContainer, workshop.RuntimeLXDVM} {
		info, warning := checkCompatible(c, yaml, s.projectId, "ws", runtime)
		c.Check(info.Slots["secret"], check.NotNil)
		c.Check(warning, check.IsNil)
	}
}
