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
	"fmt"
	"maps"
	"reflect"
	"slices"
)

// Selector holds one slot's provider keys and their values. The zero value is
// an empty selector.
type Selector struct {
	// entries maps each key the slot gave to its value, which is either a
	// string or a map[string]string. A key is present if and only if it has
	// an entry. MakeSelector is the only way to fill it, so no other value
	// types occur.
	entries map[string]any
}

// SelectorValue holds the value of one selector key, which a slot may or may
// not have given.
type SelectorValue[T string | map[string]string] struct {
	// set reports whether the slot supplied this key. It distinguishes an
	// absent key from a present zero value, such as an empty map.
	set bool

	// value is the value supplied for the key, or its type's zero value when
	// the key was absent.
	value T
}

// assignSelectorValue assigns one present entry to a field of the key type
// that fieldKeyType found for it.
//
// field must be settable and of the type that fieldInfo.kind represents. The
// error describes the fault only and does not name the key, which the caller
// adds.
//
// The following errors may be expected:
//   - [ErrSelectorTypeMismatch]: entry does not have the type that
//     fieldInfo.kind represents.
func assignSelectorValue(
	field reflect.Value,
	entry any,
	fieldInfo selectorField,
) error {
	switch fieldInfo.kind {
	case KeyTypeString:
		text, ok := entry.(string)
		if !ok {
			break
		}

		if field.Kind() == reflect.String {
			field.SetString(text)
			return nil
		}

		field.Set(reflect.ValueOf(SelectorValue[string]{
			set:   true,
			value: text,
		}))
		return nil

	case KeyTypeMapStringString:
		entries, ok := entry.(map[string]string)
		if !ok {
			break
		}

		cloned := maps.Clone(entries)
		if field.Kind() == reflect.Map {
			field.Set(reflect.ValueOf(cloned))
			return nil
		}

		field.Set(reflect.ValueOf(SelectorValue[map[string]string]{
			set:   true,
			value: cloned,
		}))
		return nil
	}

	return fmt.Errorf(
		"%w: found %T, expected %s",
		ErrSelectorTypeMismatch,
		entry,
		fieldInfo.kind,
	)
}

// Get returns the key's value and whether the slot gave it.
func (v SelectorValue[T]) Get() (T, bool) {
	return v.value, v.set
}

// IsSet reports whether the slot gave this key.
func (v SelectorValue[T]) IsSet() bool {
	return v.set
}

// MakeSelector constructs a selector from string and map-of-string values. It
// copies the supplied maps. A nil outer map gives an empty selector, and a nil
// map value is treated as an absent key. Keys are processed in lexicographic
// order, and the first error is returned.
//
// The following errors may be expected:
//   - [ErrUnsupportedSelectorValue]: a value is neither a string nor a map
//     of string to string.
func MakeSelector(values map[string]any) (Selector, error) {
	entries := make(map[string]any, len(values))

	for _, key := range slices.Sorted(maps.Keys(values)) {
		value := values[key]
		switch typed := value.(type) {
		case string:
			entries[key] = typed

		case map[string]string:
			// A typed nil map means the key was not set. A non-nil empty
			// map remains present with an empty value.
			if typed != nil {
				entries[key] = maps.Clone(typed)
			}

		default:
			return Selector{}, fmt.Errorf(
				"%w: key %q has type %T",
				ErrUnsupportedSelectorValue,
				key,
				value,
			)
		}
	}

	return Selector{entries: entries}, nil
}

// makeSelectorDestination validates dst and returns a temporary copy that can
// be modified without changing the caller's destination.
func makeSelectorDestination(dst any) (reflect.Value, error) {
	destination := reflect.ValueOf(dst)
	if destination.Kind() != reflect.Pointer {
		return reflect.Value{}, fmt.Errorf(
			"%w: destination must be a pointer to a struct, found %T",
			ErrInvalidSelectorModel,
			dst,
		)
	}

	if destination.IsNil() {
		return reflect.Value{}, fmt.Errorf(
			"%w: destination must not be nil",
			ErrInvalidSelectorModel,
		)
	}

	if destination.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf(
			"%w: destination must point to a struct, found %T",
			ErrInvalidSelectorModel,
			dst,
		)
	}

	temporary := reflect.New(destination.Elem().Type()).Elem()
	temporary.Set(destination.Elem())
	return temporary, nil
}

// Unpack fills a struct's tagged fields from the selector. Tagged fields whose
// key the slot did not give are reset to their zero value, and selector keys
// with no tagged field are ignored. A failed unpack leaves the destination
// unchanged.
//
// The following errors may be expected:
//   - [ErrInvalidSelectorModel]: dst is not a non-nil pointer to a valid
//     selector model.
//   - [ErrSelectorTypeMismatch]: a value does not have the type its field
//     represents.
func (s Selector) Unpack(dst any) error {
	temporary, err := makeSelectorDestination(dst)
	if err != nil {
		return err
	}

	fields, err := selectorFields(temporary.Type())
	if err != nil {
		return err
	}

	for _, fieldInfo := range fields {
		err := s.unpackField(temporary, fieldInfo)
		if err != nil {
			return fmt.Errorf("key %q: %w", fieldInfo.key, err)
		}
	}

	reflect.ValueOf(dst).Elem().Set(temporary)
	return nil
}

// unpackField fills the destination field that fieldInfo describes from the
// selector's entry for the field's key. A key the slot did not give resets the
// field to its zero value.
//
// destination must be an addressable struct that has the field at
// fieldInfo.index. The error describes the fault only and does not name the
// key, which the caller adds.
//
// The following errors may be expected:
//   - [ErrSelectorTypeMismatch]: the entry does not have the type the field
//     represents.
func (s Selector) unpackField(
	destination reflect.Value,
	fieldInfo selectorField,
) error {
	field := destination.FieldByIndex(fieldInfo.index)
	entry, present := s.entries[fieldInfo.key]
	if !present {
		field.Set(reflect.Zero(field.Type()))
		return nil
	}

	return assignSelectorValue(field, entry, fieldInfo)
}

// Value returns the key's value, or the zero value if it is not set.
func (v SelectorValue[T]) Value() T {
	return v.value
}
