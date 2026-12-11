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
	"testing"

	"gopkg.in/check.v1"
)

// duplicateEmbeddedOne and duplicateEmbeddedTwo declare the same key.
type duplicateEmbeddedOne struct {
	Item string `key:"item"`
}

type duplicateEmbeddedTwo struct {
	Item string `key:"item"`
}

// duplicateSelector has a duplicate key through composition.
type duplicateSelector struct {
	duplicateEmbeddedOne
	duplicateEmbeddedTwo
}

// embeddedFields contains exported fields of an unexported embedded struct.
type embeddedFields struct {
	Item string `key:"item"`
}

// embeddedNonStructSelector embeds a type that is not a struct.
type embeddedNonStructSelector struct {
	KeyType
	Collection string `key:"collection"`
}

// embeddedSelector composes a selector from embedded and direct fields.
type embeddedSelector struct {
	embeddedFields
	Account string `key:"account"`
}

// keysSuite tests key-set derivation from selector models.
type keysSuite struct{}

// optionalSelector uses optional values for both supported key types.
type optionalSelector struct {
	Name       SelectorValue[string]            `key:"name"`
	Parameters SelectorValue[map[string]string] `key:"parameters"`
}

// plainSelector uses plain fields for both supported key types.
type plainSelector struct {
	Collection string            `key:"collection"`
	Attributes map[string]string `key:"attributes"`
}

// pointerEmbeddedSelector has an unsupported embedded pointer.
type pointerEmbeddedSelector struct {
	*embeddedFields
}

// skippedSelector has a field excluded from the selector by its tag.
type skippedSelector struct {
	Collection string `key:"collection"`
	Skipped    int    `key:"-"`
}

// unexportedSelector has an unexported tagged field.
type unexportedSelector struct {
	//nolint:unused // Only reflection reads it; the test needs it unexported.
	hidden string `key:"hidden"`
}

// unsupportedSelector has an unsupported tagged field type.
type unsupportedSelector struct {
	Count int `key:"count"`
}

// untaggedSelector includes an ordinary untagged field.
type untaggedSelector struct {
	Name       string
	Collection string `key:"collection"`
}

var _ = check.Suite(&keysSuite{})

// assertErrorIs checks that err wraps target.
func assertErrorIs(c *check.C, err error, target error) {
	c.Check(errors.Is(err, target), check.Equals, true,
		check.Commentf("got %v, want %v", err, target))
}

// Test registers the key-set suite with Go's test runner.
func Test(t *testing.T) {
	check.TestingT(t)
}

// TestKeysOfEmbeddedFields checks that key derivation follows embedded value
// structs, including exported fields of an unexported embedded struct.
func (s *keysSuite) TestKeysOfEmbeddedFields(c *check.C) {
	keys, err := KeysOf[embeddedSelector]()
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"account": KeyTypeString,
		"item":    KeyTypeString,
	})
}

// TestKeysOfIgnoresEmbeddedNonStruct checks that an embedded type that is not
// a struct contributes no keys.
func (s *keysSuite) TestKeysOfIgnoresEmbeddedNonStruct(c *check.C) {
	keys, err := KeysOf[embeddedNonStructSelector]()
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"collection": KeyTypeString,
	})
}

// TestKeysOfIgnoresSkippedFields checks that a field tagged "-" contributes
// no key, whatever its type.
func (s *keysSuite) TestKeysOfIgnoresSkippedFields(c *check.C) {
	keys, err := KeysOf[skippedSelector]()
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"collection": KeyTypeString,
	})
}

// TestKeysOfIgnoresUntaggedFields checks that ordinary untagged fields do not
// enter the declared key set.
func (s *keysSuite) TestKeysOfIgnoresUntaggedFields(c *check.C) {
	keys, err := KeysOf[untaggedSelector]()
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"collection": KeyTypeString,
	})
}

// TestKeysOfPlainFields checks that string and map fields derive their
// respective key types.
func (s *keysSuite) TestKeysOfPlainFields(c *check.C) {
	keys, err := KeysOf[plainSelector]()
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"collection": KeyTypeString,
		"attributes": KeyTypeMapStringString,
	})
}

// TestKeysOfRejectsDuplicateKeys checks that duplicate tags across embedded
// structs are invalid.
func (s *keysSuite) TestKeysOfRejectsDuplicateKeys(c *check.C) {
	_, err := KeysOf[duplicateSelector]()
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestKeysOfRejectsEmbeddedPointer checks that embedded pointers are not
// supported selector models.
func (s *keysSuite) TestKeysOfRejectsEmbeddedPointer(c *check.C) {
	_, err := KeysOf[pointerEmbeddedSelector]()
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestKeysOfRejectsNonStruct checks that a non-struct model is invalid.
func (s *keysSuite) TestKeysOfRejectsNonStruct(c *check.C) {
	_, err := KeysOf[int]()
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestKeysOfRejectsUnexportedTaggedField checks that an unexported tagged
// field is invalid.
func (s *keysSuite) TestKeysOfRejectsUnexportedTaggedField(c *check.C) {
	_, err := KeysOf[unexportedSelector]()
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestKeysOfRejectsUnsupportedFieldType checks that tagged fields must use a
// supported value representation.
func (s *keysSuite) TestKeysOfRejectsUnsupportedFieldType(c *check.C) {
	_, err := KeysOf[unsupportedSelector]()
	assertErrorIs(c, err, ErrInvalidSelectorModel)
}

// TestKeysOfReturnsFreshMap checks that a caller cannot mutate a later key set.
func (s *keysSuite) TestKeysOfReturnsFreshMap(c *check.C) {
	first, err := KeysOf[plainSelector]()
	c.Assert(err, check.IsNil)
	first["collection"] = KeyTypeMapStringString
	second, err := KeysOf[plainSelector]()
	c.Assert(err, check.IsNil)
	c.Check(second["collection"], check.Equals, KeyTypeString)
}

// TestKeysOfSelectorValueFields checks that optional values derive the same
// key types as their plain counterparts.
func (s *keysSuite) TestKeysOfSelectorValueFields(c *check.C) {
	keys, err := KeysOf[optionalSelector]()
	c.Assert(err, check.IsNil)
	c.Check(keys, check.DeepEquals, KeySet{
		"name":       KeyTypeString,
		"parameters": KeyTypeMapStringString,
	})
}

// TestKeyTypeString checks that each key type describes itself and that the
// zero value is not mistaken for one.
func (s *keysSuite) TestKeyTypeString(c *check.C) {
	c.Check(KeyTypeString.String(), check.Equals, "string")
	c.Check(KeyTypeMapStringString.String(), check.Equals,
		"map of string to string")
	c.Check(KeyType(0).String(), check.Equals, "KeyType(0)")
}
