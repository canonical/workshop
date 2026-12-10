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

package wire

// RequestContext identifies the Workshop and secret slot associated with a
// request.
type RequestContext struct {
	// ProjectID identifies the project that owns the workshop.
	ProjectID string `json:"project-id"`

	// Slot is the name of the secret slot being evaluated.
	Slot string `json:"slot"`

	// Workshop is the name of the workshop that owns the slot.
	Workshop string `json:"workshop"`

	// WorkshopID is the opaque identifier of that workshop.
	WorkshopID string `json:"workshop-id"`
}

// Description describes a secret provider and the keys it supports.
type Description struct {
	// ContractVersion is the provider interface version.
	ContractVersion int `json:"contract-version"`

	// Keys maps each supported key name to its value type.
	Keys map[string]KeyType `json:"keys"`

	// Name is the provider's name.
	Name string `json:"name"`
}

// Failure describes a failure reported by a secret provider.
type Failure struct {
	// ContractVersion is the provider interface version.
	ContractVersion int `json:"contract-version"`

	// Explanation is an optional human-readable description of the failure.
	Explanation string `json:"explanation,omitempty"`

	// Status is the provider's failure status.
	Status Status `json:"status"`
}

// KeyType identifies the type of value accepted for a provider key.
type KeyType string

// Status identifies the result of a provider operation.
type Status string

// ValidateAnswer describes a provider's judgement of a selector.
type ValidateAnswer struct {
	// ContractVersion is the provider interface version.
	ContractVersion int `json:"contract-version"`

	// Explanation is optional additional detail about the judgement.
	Explanation string `json:"explanation,omitempty"`

	// Key is the selector key associated with the judgement.
	Key string `json:"key,omitempty"`

	// Status is the provider's validation outcome.
	Status Status `json:"status"`
}

// ValidateRequest asks a provider to validate one selector and its context.
type ValidateRequest struct {
	// ContractVersion is the provider interface version.
	ContractVersion int `json:"contract-version"`

	// Context identifies where the request originated.
	Context RequestContext `json:"context"`

	// RequestID uniquely identifies this request.
	RequestID string `json:"request-id"`

	// Selector contains the provider keys and values being evaluated.
	Selector map[string]any `json:"selector"`
}

const (
	// ContractVersion is the provider interface version these types represent.
	ContractVersion = 1

	// KeyTypeMapStringString identifies a map of string keys to string values.
	KeyTypeMapStringString KeyType = "map-string-string"

	// KeyTypeString identifies a string value.
	KeyTypeString KeyType = "string"

	// StatusFailed indicates that a provider could not complete a request.
	StatusFailed Status = "failed"

	// StatusMalformed indicates that a selector key has an invalid value.
	StatusMalformed Status = "malformed"

	// StatusMissing indicates that a required selector key is absent.
	StatusMissing Status = "missing"

	// StatusNotAllowed indicates that a selector key cannot be used together
	// with the other keys in the selector.
	StatusNotAllowed Status = "not-allowed"

	// StatusValid indicates that a selector is acceptable to the provider.
	StatusValid Status = "valid"
)
