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

// RequestContext is what Workshop tells a provider about where a request
// comes from. A provider may use it to make better decisions, such as
// whether a slot may use a key, but it does not identify the request.
type RequestContext struct {
	// ProjectID identifies the project that owns the workshop.
	ProjectID string

	// Slot is the name of the secret slot the request is for.
	Slot string

	// Workshop is the name of the workshop that owns the slot.
	Workshop string

	// WorkshopID identifies the workshop. Unlike its name, it is not
	// reused by another workshop.
	WorkshopID string
}

// RequestID identifies one request. It is opaque: a provider does not parse
// or change it.
type RequestID string

// ValidateRequest asks a provider to validate one slot's selector.
type ValidateRequest struct {
	// Context describes where the request comes from.
	Context RequestContext

	// ID identifies the request.
	ID RequestID

	// Selector holds the slot's provider keys and their values. Workshop
	// has already parsed it, but the provider has not validated it.
	Selector Selector
}

// String returns a representation of the request ID that a provider may give
// to another system as an opaque identifier. Two equal request IDs always
// give the same string. The string is not promised to be the ID as Workshop
// sent it. It implements the [fmt.Stringer] interface.
func (id RequestID) String() string {
	return string(id)
}
