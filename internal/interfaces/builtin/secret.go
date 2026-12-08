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

package builtin

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/canonical/workshop/internal/interfaces"
	"github.com/canonical/workshop/internal/sdk"
)

// secretInterface is the built-in interface for routing secrets from
// the user's host keyring to SDKs. Plugs declare an SDK's need for a
// secret; slots on the system SDK describe where the secret is found
// in the host keyring. The interface carries no backend hooks: secret
// values are resolved at request time via the workshop secret socket
// and never configured into the container.
type secretInterface struct{}

// secretBaseDeclarationPlugs extends the base declaration with the plug
// side policy for the secret interface: only regular SDKs may declare
// secret plugs, and while users may connect them freely, they are never
// auto-connected — a secret must always be attached by an explicit
// user decision.
const secretBaseDeclarationPlugs = `
  secret:
    allow-installation:
      plug-sdk-type:
        - regular
    allow-connection: true
    allow-auto-connection: false
`

// secretBaseDeclarationSlots extends the base declaration with the slot
// side policy for the secret interface: only the system SDK may declare
// secret slots, as slots carry the host keyring lookup details for a
// workshop. Like the plug side, connections are user-initiated only and
// never auto-connected.
const secretBaseDeclarationSlots = `
  secret:
    allow-installation:
      slot-sdk-type:
        - system
    allow-connection: true
    allow-auto-connection: false
`

const (
	// defaultSecretCollection is used when a secret slot does not select a host
	// keyring collection.
	defaultSecretCollection = "default"

	// secretSlotAttributesKey identifies the host keyring search attributes in
	// a secret slot.
	secretSlotAttributesKey = "attributes"

	// secretSlotCollectionKey identifies the optional host keyring collection
	// in a secret slot.
	secretSlotCollectionKey = "collection"

	// builtinProviderKeyring is the name of the built-in host keyring provider.
	builtinProviderKeyring = "keyring"

	// secretSlotMaxAttrs is the most top-level keys a secret slot may
	// declare. See the specification, "Limits on slot keys".
	secretSlotMaxAttrs = 16

	// secretSlotMaxKeyNameLen is the longest a key name may be, in
	// characters. It applies to top-level keys and to map entry names.
	secretSlotMaxKeyNameLen = 256

	// secretSlotMaxMapEntries is the most entries a single map value may
	// hold.
	secretSlotMaxMapEntries = 16

	// secretSlotMaxStringValueLen is the longest a value of type string
	// may be, in characters. It applies to top-level string values and
	// to map entry values, but not to key names.
	secretSlotMaxStringValueLen = 512

	// secretSlotProviderKey identifies the secret provider a slot names.
	secretSlotProviderKey = "provider"

	// secretSummary describes the purpose of the secret interface.
	secretSummary = `allows SDKs to consume secrets from the host keyring`
)

// containsControlChar reports whether s contains any Unicode control
// character.
func containsControlChar(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}

// truncateForError returns a representation of s safe for error messages.
// Callers use it when a slot key or entry name failed validation and must
// appear in the diagnostic identifying the fault. The name could be
// arbitrarily large, so it is quoted with %q (which escapes control
// characters and invalid UTF-8) and truncated at 80 bytes with "…" so the
// error output stays bounded.
func truncateForError(s string) string {
	const maxDisplay = 80
	if len(s) <= maxDisplay {
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprintf("%q…", s[:maxDisplay])
}

// typeName returns a human-readable name for a Go value's kind. Callers use
// it when a slot value has an unsupported type and the diagnostic must tell
// the user what was found without printing the value itself. It maps common
// kinds to short names ("number", "list") and returns "unknown" for
// anything unrecognised.
func typeName(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case map[string]any:
		return "map"
	case bool:
		return "bool"
	case float64, int64:
		return "number"
	case []any:
		return "list"
	default:
		return "unknown"
	}
}

// validateSlotKeyName checks that name is valid under the limits on slot key
// names. It returns a bare description of the problem; callers add the name's
// position in the slot. Length is checked first so that later checks on
// strings that exceed the limit do not process an unbounded input.
func validateSlotKeyName(name string) error {
	if utf8.RuneCountInString(name) > secretSlotMaxKeyNameLen {
		return fmt.Errorf("exceeds maximum length of %d characters",
			secretSlotMaxKeyNameLen)
	}
	if !utf8.ValidString(name) {
		return errors.New("is not valid UTF-8")
	}
	if strings.TrimSpace(name) == "" {
		return errors.New("cannot be empty")
	}
	if containsControlChar(name) {
		return errors.New("contains control characters")
	}
	return nil
}

// validateSlotKeyValue validates a single top-level key and its value against
// the limits common to all secret providers.
func validateSlotKeyValue(key string, rawValue any) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("key name cannot be empty")
	}
	if err := validateSlotKeyName(key); err != nil {
		return fmt.Errorf("key %s %v", truncateForError(key), err)
	}

	switch value := rawValue.(type) {
	case string:
		if err := validateSlotStringValue(value); err != nil {
			return fmt.Errorf("key %q value %v", key, err)
		}
	case map[string]any:
		if err := validateSlotMapValue(value); err != nil {
			return fmt.Errorf("key %q %v", key, err)
		}
	default:
		return fmt.Errorf("key %q must be a string or map, found %s",
			key, typeName(value))
	}

	return nil
}

// validateSlotLimits applies the limits on slot keys that are common to all
// secret providers, returning an error for the first violation found. It
// checks the number of keys, each key and map entry name, and each value's
// type, length, and content.
func validateSlotLimits(attrs map[string]any) error {
	if len(attrs) > secretSlotMaxAttrs {
		return fmt.Errorf("slot has %d keys, maximum is %d",
			len(attrs), secretSlotMaxAttrs)
	}

	for _, key := range slices.Sorted(maps.Keys(attrs)) {
		if err := validateSlotKeyValue(key, attrs[key]); err != nil {
			return err
		}
	}

	return nil
}

// validateSlotMapValue checks that a map value is valid under the limits on
// slot map values. It returns a bare description of the problem that may
// include the entry key at fault; callers add the top-level key position.
func validateSlotMapValue(value map[string]any) error {
	if len(value) > secretSlotMaxMapEntries {
		return fmt.Errorf("has %d entries, maximum is %d",
			len(value), secretSlotMaxMapEntries)
	}
	for _, entryKey := range slices.Sorted(maps.Keys(value)) {
		entryValue := value[entryKey]

		if strings.TrimSpace(entryKey) == "" {
			return errors.New("entry name cannot be empty")
		}
		if err := validateSlotKeyName(entryKey); err != nil {
			return fmt.Errorf("entry %s %v",
				truncateForError(entryKey), err)
		}
		entryString, ok := entryValue.(string)
		if !ok {
			return fmt.Errorf(
				"entry %q must be a string, found %s",
				entryKey, typeName(entryValue))
		}
		if err := validateSlotStringValue(entryString); err != nil {
			return fmt.Errorf("entry %q value %v",
				entryKey, err)
		}
	}
	return nil
}

// validateSlotStringValue checks that value is valid under the limits on slot
// string values. It returns a bare description of the problem; callers add
// the value's position in the slot. Length is checked first so that later
// checks on strings that exceed the limit do not process an unbounded input.
func validateSlotStringValue(value string) error {
	if utf8.RuneCountInString(value) > secretSlotMaxStringValueLen {
		return fmt.Errorf("exceeds maximum length of %d characters",
			secretSlotMaxStringValueLen)
	}
	if !utf8.ValidString(value) {
		return errors.New("is not valid UTF-8")
	}
	if strings.TrimSpace(value) == "" {
		return errors.New("cannot be empty")
	}
	if containsControlChar(value) {
		return errors.New("contains control characters")
	}
	return nil
}

// AutoConnect implements [interfaces.Interface]. It returns true to
// defer entirely to the base declaration policy, which denies
// auto-connection for secrets: a secret must always be attached by an
// explicit user decision.
func (secretInterface) AutoConnect(_ *sdk.PlugInfo, _ *sdk.SlotInfo) bool {
	return true
}

// BeforePrepareSlot validates and normalizes the host keyring lookup details
// declared by a secret slot.
func (secretInterface) BeforePrepareSlot(slot *sdk.SlotInfo) error {
	if slot.Sdk.Type != sdk.System {
		return errors.New(
			"secret interface slots are only supported by the system SDK")
	}

	// Limits on slot keys apply to all providers.
	if err := validateSlotLimits(slot.Attrs); err != nil {
		return err
	}

	knownSlotKeys := []string{
		secretSlotAttributesKey,
		secretSlotCollectionKey,
		secretSlotProviderKey,
	}
	attrKeys := slices.Collect(maps.Keys(slot.Attrs))
	unknownKeys := slices.DeleteFunc(attrKeys, func(key string) bool {
		return slices.Contains(knownSlotKeys, key)
	})
	if len(unknownKeys) > 0 {
		return errors.New("unsupported keys found in secret slot")
	}

	if err := validateProvider(slot.Attrs); err != nil {
		return fmt.Errorf("validating provider: %w", err)
	}

	rawAttributes, exists := slot.Attrs[secretSlotAttributesKey]
	if !exists {
		return errors.New(`secret interface slot must contain "attributes"`)
	}

	attributes, ok := rawAttributes.(map[string]any)
	if !ok {
		return errors.New(`secret interface slot "attributes" must be a map`)
	}
	if len(attributes) == 0 {
		return errors.New("at least one attribute must be defined for a secret slot")
	}

	rawCollection, exists := slot.Attrs[secretSlotCollectionKey]
	if !exists {
		slot.Attrs[secretSlotCollectionKey] = defaultSecretCollection
		return nil
	}

	_, isString := rawCollection.(string)
	if !isString {
		return errors.New("secret slot collection key must have a string value")
	}

	return nil
}

func init() {
	registerIface(secretInterface{})
}

// MaintainConnection implements [interfaces.Interface]. It keeps the
// connection while the slot's host keyring lookup is unchanged: a different
// collection or a different set of search attributes resolves a different
// secret. The plug carries no definition attributes.
func (secretInterface) MaintainConnection(
	_ *sdk.PlugInfo, _ map[string]any,
	slot *sdk.SlotInfo, oldSlotAttrs map[string]any,
) bool {
	return secretSlotLookupEqual(oldSlotAttrs, slot.Attrs)
}

// secretSlotLookupEqual reports whether two secret slot attribute maps carry
// the same secret lookup: the same provider, the same collection, and the
// same search attributes. An absent provider and the explicit keyring provider
// are treated as equivalent, because both mean the host keyring.
func secretSlotLookupEqual(oldAttrs, newAttrs map[string]any) bool {
	if effectiveProvider(oldAttrs) != effectiveProvider(newAttrs) {
		return false
	}

	oldCollection, _ := oldAttrs[secretSlotCollectionKey].(string)
	newCollection, _ := newAttrs[secretSlotCollectionKey].(string)
	if oldCollection != newCollection {
		return false
	}

	oldAttributes, _ := oldAttrs[secretSlotAttributesKey].(map[string]any)
	newAttributes, _ := newAttrs[secretSlotAttributesKey].(map[string]any)
	return maps.Equal(oldAttributes, newAttributes)
}

// effectiveProvider returns the provider name from a slot's attribute map.
// An absent or blank provider defaults to the keyring.
func effectiveProvider(attrs map[string]any) string {
	provider, _ := attrs[secretSlotProviderKey].(string)
	if provider == "" {
		return builtinProviderKeyring
	}
	return provider
}

// validateProvider checks that the provider named in the slot attributes
// is accepted. An absent provider defaults to the keyring and is accepted
// without error. A non-string or blank value is rejected, as is any name
// other than the built-in keyring provider.
func validateProvider(attrs map[string]any) error {
	rawProvider, hasProvider := attrs[secretSlotProviderKey]
	if !hasProvider {
		return nil
	}

	provider, ok := rawProvider.(string)
	if !ok {
		return fmt.Errorf(
			`%q key must be a string`,
			secretSlotProviderKey,
		)
	}

	if strings.TrimSpace(provider) == "" {
		return fmt.Errorf(
			`%q key must not be empty`,
			secretSlotProviderKey,
		)
	}

	if provider != builtinProviderKeyring {
		return fmt.Errorf(
			`unknown provider %q`,
			provider,
		)
	}
	return nil
}

// Name implements [interfaces.Interface], returning the unique name of
// the secret interface.
func (secretInterface) Name() string {
	return "secret"
}

// StaticInfo implements [interfaces.StaticInfoProvider], supplying the
// summary and base declaration policy for the secret interface.
func (secretInterface) StaticInfo() interfaces.StaticInfo {
	return interfaces.StaticInfo{
		Summary:              secretSummary,
		BaseDeclarationPlugs: secretBaseDeclarationPlugs,
		BaseDeclarationSlots: secretBaseDeclarationSlots,
	}
}
