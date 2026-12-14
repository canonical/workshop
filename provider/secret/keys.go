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
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/canonical/workshop/provider/secret/wire"
)

// KeySet declares the names and value types accepted by a provider.
type KeySet map[string]KeyType

// KeyType identifies the type of value accepted for a provider key. The zero
// value is not a key type.
type KeyType int

// selectorField describes one tagged field in a selector model.
type selectorField struct {
	// index is the field's position for reflect.Value.FieldByIndex, starting
	// from the model's own fields. It has more than one element when the
	// field is reached through an embedded struct.
	index []int

	// key is the selector key named by the field's key tag.
	key string

	// kind is the key type the field's Go type represents, whether a plain
	// type or a SelectorValue of it.
	kind KeyType
}

const (
	// KeyTypeString identifies a string value.
	KeyTypeString KeyType = iota + 1

	// KeyTypeMapStringString identifies a map of string keys to string values.
	KeyTypeMapStringString
)

// collectEmbeddedFields gathers the tagged fields of one embedded struct.
//
// fieldInfo must be an embedded field without a key tag. An embedded type
// that is not a struct contributes no fields. prefix and seen are as for
// [collectSelectorFields], which it calls for an embedded struct.
//
// It returns an error when the embedded type is a pointer to a struct, or
// when the struct's own fields are not valid. The errors do not name
// fieldInfo, which the caller adds.
func collectEmbeddedFields(
	fieldInfo reflect.StructField,
	prefix []int,
	seen map[string]bool,
) ([]selectorField, error) {
	if isEmbeddedPointer(fieldInfo.Type) {
		return nil, fmt.Errorf(
			"embedded pointer %s not supported",
			fieldInfo.Type,
		)
	}

	if fieldInfo.Type.Kind() != reflect.Struct {
		return nil, nil
	}

	return collectSelectorFields(
		fieldInfo.Type,
		slices.Concat(prefix, fieldInfo.Index),
		seen,
	)
}

// collectSelectorFields gathers the tagged fields of a selector model into
// one key namespace, in declaration order, following embedded structs.
//
// modelType must be a struct type. prefix is the index path of modelType
// within the whole model, and is empty for the model itself. seen must be a
// non-nil set shared by every call for one model. It holds each key
// already claimed, and this function adds the key of every field it returns.
// It also owns the detection of duplicate keys, which are an error.
//
// Fields tagged "-" and untagged fields are skipped. An embedded struct
// without a key tag has its fields gathered as if they were declared in the
// enclosing struct. An embedded pointer is an error.
//
// Errors name the field they concern, and each embedding level adds its own,
// so the result reads as a path to the field. They do not wrap
// [ErrInvalidSelectorModel], which [selectorFields] adds. After an error the
// contents of seen are unspecified.
func collectSelectorFields(
	modelType reflect.Type,
	prefix []int,
	seen map[string]bool,
) ([]selectorField, error) {
	fields := []selectorField{}
	for fieldInfo := range modelType.Fields() {
		tag, tagged := fieldInfo.Tag.Lookup("key")
		if tag == "-" {
			continue
		}

		if fieldInfo.Anonymous && !tagged {
			nested, err := collectEmbeddedFields(fieldInfo, prefix, seen)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", fieldInfo.Name, err)
			}
			fields = append(fields, nested...)
			continue
		}

		if !tagged {
			continue
		}

		field, err := makeSelectorField(fieldInfo, tag, prefix)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", fieldInfo.Name, err)
		}

		if seen[field.key] {
			return nil, fmt.Errorf(
				"field %q: duplicate key %q",
				fieldInfo.Name,
				field.key,
			)
		}

		seen[field.key] = true
		fields = append(fields, field)
	}

	return fields, nil
}

// fieldKeyType returns the key type that a struct field type represents,
// and whether the field type is supported. A string represents a string key,
// and a map of string to string represents a map key. A [SelectorValue] of
// either represents the same key type as the type it holds.
func fieldKeyType(fieldType reflect.Type) (KeyType, bool) {
	switch fieldType {
	case reflect.TypeFor[string](),
		reflect.TypeFor[SelectorValue[string]]():
		return KeyTypeString, true

	case reflect.TypeFor[map[string]string](),
		reflect.TypeFor[SelectorValue[map[string]string]]():
		return KeyTypeMapStringString, true
	}

	return 0, false
}

// isEmbeddedPointer reports whether the type of an embedded field is a pointer
// to a struct, so that a caller can reject it.
//
// A selector model may embed a struct by value to share keys:
//
//	type model struct {
//		common
//	}
//
// It may not embed one by pointer:
//
//	type model struct {
//		*common
//	}
//
// A pointer is nil until something allocates it, and unpacking has no way to
// tell whether the model's author wants the framework to do so. Rather than
// guess, the model is rejected. isEmbeddedPointer is the check, and it does
// not look at whether the field is embedded, which the caller establishes.
func isEmbeddedPointer(fieldType reflect.Type) bool {
	if fieldType.Kind() != reflect.Pointer {
		return false
	}
	return fieldType.Elem().Kind() == reflect.Struct
}

// KeysOf derives a key set from a struct's tagged fields.
//
// The following errors may be expected:
//   - [ErrInvalidSelectorModel]: T is not a valid selector model.
func KeysOf[T any]() (KeySet, error) {
	fields, err := selectorFields(reflect.TypeFor[T]())
	if err != nil {
		return nil, err
	}

	keys := make(KeySet, len(fields))
	for _, field := range fields {
		keys[field.key] = field.kind
	}
	return keys, nil
}

// makeSelectorField describes one tagged field of a selector model.
//
// The caller must pass a field that carries a key tag, with tag holding that
// tag's value, and must already have handled fields tagged "-" and untagged
// fields. prefix is the index path of the struct that contains the field, and
// is empty for a field of the model itself.
//
// The tag is used as the key name as given. makeSelectorField does not check
// it, so an empty or otherwise unusual name is accepted, and it does not keep
// track of keys already used. The caller owns both, including detecting
// duplicate keys.
//
// On success the field's index is prefix followed by the field's own index,
// in storage that does not share memory with prefix. The errors it returns
// describe the fault only. They do not name the field, which the caller
// adds. It returns an error when the field is not exported, or when its type
// is not a string, a map of string to string, or a [SelectorValue] of either.
func makeSelectorField(
	fieldInfo reflect.StructField,
	tag string,
	prefix []int,
) (selectorField, error) {
	if fieldInfo.PkgPath != "" {
		return selectorField{}, errors.New("must be exported")
	}

	kind, ok := fieldKeyType(fieldInfo.Type)
	if !ok {
		return selectorField{}, fmt.Errorf(
			"type %s not supported",
			fieldInfo.Type,
		)
	}

	field := selectorField{
		index: slices.Concat(prefix, fieldInfo.Index),
		key:   tag,
		kind:  kind,
	}
	return field, nil
}

// selectorFields returns the tagged fields in a selector model, following
// embedded value structs.
//
// The following errors may be expected:
//   - [ErrInvalidSelectorModel]: modelType is not a struct, or its fields
//     do not form a valid selector model.
func selectorFields(modelType reflect.Type) ([]selectorField, error) {
	if modelType.Kind() != reflect.Struct {
		return nil, fmt.Errorf(
			"%w: must be a struct, found %s",
			ErrInvalidSelectorModel,
			modelType,
		)
	}

	fields, err := collectSelectorFields(modelType, nil, map[string]bool{})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSelectorModel, err)
	}
	return fields, nil
}

// String describes the key type for use in messages. It is not the type's
// representation in the provider interface, and nothing should parse it.
func (t KeyType) String() string {
	switch t {
	case KeyTypeString:
		return "string"

	case KeyTypeMapStringString:
		return "map of string to string"
	}

	return fmt.Sprintf("KeyType(%d)", int(t))
}

// wireKeySet translates a key set into its representation in the provider
// interface. A nil key set gives an empty one.
//
// The following errors may be expected:
//   - [errUnknownKeyType]: a key's type has no representation.
func (keys KeySet) wireKeySet() (map[string]wire.KeyType, error) {
	translated := make(map[string]wire.KeyType, len(keys))
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		keyType, err := keys[key].wireKeyType()
		if err != nil {
			return nil, fmt.Errorf("key %q: %w", key, err)
		}
		translated[key] = keyType
	}
	return translated, nil
}

// wireKeyType translates the key type into its representation in the
// provider interface.
//
// The following errors may be expected:
//   - [errUnknownKeyType]: the key type has no representation.
func (t KeyType) wireKeyType() (wire.KeyType, error) {
	switch t {
	case KeyTypeString:
		return wire.KeyTypeString, nil

	case KeyTypeMapStringString:
		return wire.KeyTypeMapStringString, nil
	}

	return "", fmt.Errorf("%w: %d", errUnknownKeyType, int(t))
}
