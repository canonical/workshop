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

// duplicateEmbeddedOne declares the key that duplicateEmbeddedTwo also
// declares.
type duplicateEmbeddedOne struct {
	Item string `key:"item"`
}

// duplicateEmbeddedTwo declares the key that duplicateEmbeddedOne also
// declares.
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

// embeddedSelector composes a selector from embedded and direct fields.
type embeddedSelector struct {
	embeddedFields
	Account string `key:"account"`
}

// embeddedTokenPointerSelector embeds a pointer to a type that is not a
// struct beside a tagged field.
type embeddedTokenPointerSelector struct {
	*token
	Collection string `key:"collection"`
}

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

// skippedSelector has a field excluded from the selector by its tag.
type skippedSelector struct {
	Collection string `key:"collection"`
	Skipped    int    `key:"-"`
}

// token is a named type that is not a struct.
type token string

// untaggedSelector includes an ordinary untagged field.
type untaggedSelector struct {
	Name       string
	Collection string `key:"collection"`
}
