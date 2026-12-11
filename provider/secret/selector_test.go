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
	"errors"

	"gopkg.in/check.v1"
)

// selectorSuite tests selector construction, ownership and unpacking.
type selectorSuite struct{}

var _ = check.Suite(&selectorSuite{})

// mustSelector constructs a selector or fails the test.
func mustSelector(c *check.C, values map[string]any) Selector {
	value, err := MakeSelector(values)
	c.Assert(err, check.IsNil)
	return value
}

// TestMakeSelectorAcceptsNilValues checks that a nil outer map constructs a
// selector that holds no keys, so no optional value unpacked from it is set.
func (s *selectorSuite) TestMakeSelectorAcceptsNilValues(c *check.C) {
	selector := mustSelector(c, nil)

	var destination optionalSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Name.IsSet(), check.Equals, false)
	c.Check(destination.Parameters.IsSet(), check.Equals, false)
}

// TestMakeSelectorCopiesValues checks that later changes to the input maps do
// not alter the selector.
func (s *selectorSuite) TestMakeSelectorCopiesValues(c *check.C) {
	attributes := map[string]string{"service": "github"}
	values := map[string]any{
		"collection": "default",
		"attributes": attributes,
	}
	selector := mustSelector(c, values)
	values["collection"] = "changed"
	attributes["service"] = "changed"

	var destination plainSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Collection, check.Equals, "default")
	c.Check(destination.Attributes, check.DeepEquals,
		map[string]string{"service": "github"})
}

// TestMakeSelectorRejectsUnsupportedType checks that values other than
// strings and string maps are rejected.
func (s *selectorSuite) TestMakeSelectorRejectsUnsupportedType(c *check.C) {
	_, err := MakeSelector(map[string]any{"count": 2})
	assertErrorIs(c, err, ErrUnsupportedSelectorValue)
}

// TestMakeSelectorReturnsFirstErrorInKeyOrder checks that the first error
// is reported in lexicographic key order.
func (s *selectorSuite) TestMakeSelectorReturnsFirstErrorInKeyOrder(
	c *check.C,
) {
	_, err := MakeSelector(map[string]any{
		"zeta":  1,
		"alpha": false,
	})
	assertErrorIs(c, err, ErrUnsupportedSelectorValue)
	c.Check(err, check.ErrorMatches, `.*"alpha".*`)
}

// TestMakeSelectorTreatsNilMapAsAbsent checks that a typed nil map is
// equivalent to an absent key.
func (s *selectorSuite) TestMakeSelectorTreatsNilMapAsAbsent(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"parameters": map[string]string(nil),
	})
	var destination optionalSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Parameters.IsSet(), check.Equals, false)
}

// TestUnpackCopiesMapValues checks that a destination map cannot mutate the
// selector's stored value.
func (s *selectorSuite) TestUnpackCopiesMapValues(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"attributes": map[string]string{"service": "github"},
	})
	var destination plainSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	destination.Attributes["service"] = "changed"

	var next plainSelector
	err = selector.Unpack(&next)
	c.Assert(err, check.IsNil)
	c.Check(next.Attributes, check.DeepEquals,
		map[string]string{"service": "github"})
}

// TestUnpackDeepSiblingEmbedding checks that sibling embedded structs below
// several levels of embedding each unpack into their own fields.
func (s *selectorSuite) TestUnpackDeepSiblingEmbedding(c *check.C) {
	type siblingOne struct {
		One string `key:"one"`
	}
	type siblingTwo struct {
		Two string `key:"two"`
	}
	type siblings struct {
		siblingOne
		siblingTwo
	}
	type levelThree struct{ siblings }
	type levelTwo struct{ levelThree }
	type levelOne struct{ levelTwo }
	type model struct {
		levelOne
		Top string `key:"top"`
	}

	selector := mustSelector(c, map[string]any{
		"one": "1",
		"two": "2",
		"top": "t",
	})
	var destination model
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.One, check.Equals, "1")
	c.Check(destination.Two, check.Equals, "2")
	c.Check(destination.Top, check.Equals, "t")
}

// TestUnpackIgnoresUnknownKeys checks that unpacking a subset does not reject
// selector keys without destination fields.
func (s *selectorSuite) TestUnpackIgnoresUnknownKeys(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"collection": "default",
		"unknown":    "ignored",
	})
	var destination struct {
		Collection string `key:"collection"`
	}
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Collection, check.Equals, "default")
}

// TestUnpackIsAtomicOnTypeMismatch checks that a failed unpack leaves every
// field of the destination as it was, including fields that came before the
// one that failed.
func (s *selectorSuite) TestUnpackIsAtomicOnTypeMismatch(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"collection": "default",
		"attributes": "not a map",
	})
	destination := plainSelector{
		Collection: "before",
		Attributes: map[string]string{"before": "value"},
	}
	err := selector.Unpack(&destination)
	c.Assert(err, check.NotNil)
	c.Check(destination.Collection, check.Equals, "before")
	c.Check(destination.Attributes, check.DeepEquals,
		map[string]string{"before": "value"})
}

// TestUnpackLeavesSkippedFieldsAlone checks that a field tagged "-" keeps its
// value when a selector is unpacked.
func (s *selectorSuite) TestUnpackLeavesSkippedFieldsAlone(c *check.C) {
	selector := mustSelector(c, map[string]any{"collection": "default"})
	destination := skippedSelector{Skipped: 7}
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Skipped, check.Equals, 7)
}

// TestUnpackPreservesEmbeddedPointerToNonStruct checks that unpacking leaves
// an untagged embedded pointer to a type that is not a struct pointing where
// it did.
func (s *selectorSuite) TestUnpackPreservesEmbeddedPointerToNonStruct(
	c *check.C,
) {
	selector := mustSelector(c, map[string]any{"collection": "default"})
	preserved := token("preserved")
	destination := embeddedTokenPointerSelector{token: &preserved}
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.token, check.Equals, &preserved)
}

// TestUnpackPreservesUntaggedFields checks that unpacking leaves fields
// without a key tag as they were.
func (s *selectorSuite) TestUnpackPreservesUntaggedFields(c *check.C) {
	selector := mustSelector(c, map[string]any{"collection": "default"})
	destination := untaggedSelector{Name: "preserved"}
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Name, check.Equals, "preserved")
}

// TestUnpackRejectsDuplicateEmbeddedKeys checks that duplicate tags across
// embedded structs are reported.
func (s *selectorSuite) TestUnpackRejectsDuplicateEmbeddedKeys(c *check.C) {
	selector := mustSelector(c, nil)
	var destination duplicateSelector
	err := selector.Unpack(&destination)
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestUnpackRejectsMapForStringKey checks that a map given for a string key
// is rejected as a type mismatch.
func (s *selectorSuite) TestUnpackRejectsMapForStringKey(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"collection": map[string]string{"a": "b"},
	})
	var destination plainSelector
	err := selector.Unpack(&destination)
	assertErrorIs(c, err, ErrSelectorTypeMismatch)
}

// TestUnpackRejectsMismatchForSelectorValue checks that the same type check
// applies to optional fields.
func (s *selectorSuite) TestUnpackRejectsMismatchForSelectorValue(
	c *check.C,
) {
	selector := mustSelector(c, map[string]any{"name": map[string]string{}})
	var destination optionalSelector
	err := selector.Unpack(&destination)
	assertErrorIs(c, err, ErrSelectorTypeMismatch)
}

// TestUnpackRejectsNilDestination checks that a nil pointer is not a valid
// destination.
func (s *selectorSuite) TestUnpackRejectsNilDestination(c *check.C) {
	selector := mustSelector(c, nil)
	var destination *plainSelector
	err := selector.Unpack(destination)
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestUnpackRejectsNonPointerDestination checks that a struct value is not a
// valid destination.
func (s *selectorSuite) TestUnpackRejectsNonPointerDestination(c *check.C) {
	selector := mustSelector(c, nil)
	err := selector.Unpack(plainSelector{})
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestUnpackRejectsNonStructDestination checks that a pointer to a non-struct
// value is not a valid destination.
func (s *selectorSuite) TestUnpackRejectsNonStructDestination(c *check.C) {
	selector := mustSelector(c, nil)
	destination := "value"
	err := selector.Unpack(&destination)
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestUnpackRejectsStringForMapKey checks that a string given for a map key
// is rejected as a type mismatch and not as an invalid model.
func (s *selectorSuite) TestUnpackRejectsStringForMapKey(c *check.C) {
	selector := mustSelector(c, map[string]any{"attributes": "not a map"})
	var destination plainSelector
	err := selector.Unpack(&destination)
	assertErrorIs(c, err, ErrSelectorTypeMismatch)
	c.Check(errors.Is(err, ErrInvalidSelectorModel), check.Equals, false)
}

// TestUnpackResetsMissingFields checks that a tagged field whose key the slot
// did not give is reset to its zero value.
func (s *selectorSuite) TestUnpackResetsMissingFields(c *check.C) {
	selector := mustSelector(c, nil)
	destination := plainSelector{
		Collection: "before",
		Attributes: map[string]string{"before": "value"},
	}
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Collection, check.Equals, "")
	c.Check(destination.Attributes, check.IsNil)
}

// TestUnpackSelectorValueEmptyMap checks that a present empty map is
// returned as an empty map by Get and Value.
func (s *selectorSuite) TestUnpackSelectorValueEmptyMap(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"parameters": map[string]string{},
	})
	var destination optionalSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	value, _ := destination.Parameters.Get()
	c.Check(value, check.DeepEquals, map[string]string{})
	c.Check(destination.Parameters.Value(), check.DeepEquals,
		map[string]string{})
}

// TestUnpackSelectorValueMapIsCopied checks that an optional map value
// cannot mutate the selector's stored value.
func (s *selectorSuite) TestUnpackSelectorValueMapIsCopied(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"parameters": map[string]string{"a": "b"},
	})
	var first optionalSelector
	c.Assert(selector.Unpack(&first), check.IsNil)
	first.Parameters.Value()["a"] = "changed"

	var second optionalSelector
	c.Assert(selector.Unpack(&second), check.IsNil)
	c.Check(second.Parameters.Value(), check.DeepEquals,
		map[string]string{"a": "b"})
}

// TestUnpackSelectorValuePresence checks that optional values distinguish an
// absent key from a present empty map.
func (s *selectorSuite) TestUnpackSelectorValuePresence(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"parameters": map[string]string{},
	})
	var destination optionalSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Name.IsSet(), check.Equals, false)
	c.Check(destination.Parameters.IsSet(), check.Equals, true)
}

// TestUnpackSelectorValueString checks that optional string values expose
// their value and presence through Get and Value.
func (s *selectorSuite) TestUnpackSelectorValueString(c *check.C) {
	selector := mustSelector(c, map[string]any{"name": "example"})
	var destination optionalSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	value, present := destination.Name.Get()
	c.Check(present, check.Equals, true)
	c.Check(value, check.Equals, "example")
	c.Check(destination.Name.Value(), check.Equals, "example")
}

// TestUnpackTaggedEmbeddedSelectorValue checks that a tagged embedded
// optional value is filled like any other tagged field.
func (s *selectorSuite) TestUnpackTaggedEmbeddedSelectorValue(c *check.C) {
	selector := mustSelector(c, map[string]any{"name": "example"})
	var destination struct {
		SelectorValue[string] `key:"name"`
	}
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Value(), check.Equals, "example")
}

// TestUnpackUsesEmbeddedFields checks that unpacking follows embedded value
// structs, including exported fields of an unexported embedded struct.
func (s *selectorSuite) TestUnpackUsesEmbeddedFields(c *check.C) {
	selector := mustSelector(c, map[string]any{
		"account": "Canonical",
		"item":    "Registry",
	})
	var destination embeddedSelector
	err := selector.Unpack(&destination)
	c.Assert(err, check.IsNil)
	c.Check(destination.Account, check.Equals, "Canonical")
	c.Check(destination.Item, check.Equals, "Registry")
}
