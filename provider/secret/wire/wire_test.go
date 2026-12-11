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

import (
	"encoding/json"
	"testing"

	"gopkg.in/check.v1"
)

// wireSuite tests the provider interface's JSON contract.
type wireSuite struct{}

var _ = check.Suite(&wireSuite{})

// assertJSONMatches compares two JSON objects without depending on whitespace
// or object member order.
func assertJSONMatches(c *check.C, actual []byte, expected string) {
	var actualValue any
	err := json.Unmarshal(actual, &actualValue)
	c.Assert(err, check.IsNil)
	var expectedValue any
	err = json.Unmarshal([]byte(expected), &expectedValue)
	c.Assert(err, check.IsNil)
	c.Check(actualValue, check.DeepEquals, expectedValue)
}

// Test registers the wire contract suite with Go's test runner.
func Test(t *testing.T) {
	check.TestingT(t)
}

// TestDescriptionJSON checks that describe answers use the contract's field
// names and key types.
func (s *wireSuite) TestDescriptionJSON(c *check.C) {
	value := Description{
		ContractVersion: ContractVersion,
		Keys: map[string]KeyType{
			"account":    KeyTypeString,
			"vault":      KeyTypeString,
			"item":       KeyTypeString,
			"section":    KeyTypeString,
			"field":      KeyTypeString,
			"parameters": KeyTypeMapStringString,
			"secret-ref": KeyTypeString,
		},
		Name: "1password",
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"name": "1password",
		"contract-version": 1,
		"keys": {
			"account": "string",
			"vault": "string",
			"item": "string",
			"section": "string",
			"field": "string",
			"parameters": "map-string-string",
			"secret-ref": "string"
		}
	}`)
}

// TestFailureJSON checks that brief-run failures carry a version, status and
// explanation, with no validation key.
func (s *wireSuite) TestFailureJSON(c *check.C) {
	value := Failure{
		ContractVersion: ContractVersion,
		Explanation:     "unexpected response from the application",
		Status:          StatusFailed,
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"contract-version": 1,
		"status": "failed",
		"explanation": "unexpected response from the application"
	}`)
}

// TestValidateAnswerFailedJSON checks that a failed answer carries its
// version, status and explanation.
func (s *wireSuite) TestValidateAnswerFailedJSON(c *check.C) {
	value := ValidateAnswer{
		ContractVersion: ContractVersion,
		Explanation:     "timed out",
		Status:          StatusFailed,
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"contract-version": 1,
		"status": "failed",
		"explanation": "timed out"
	}`)
}

// TestValidateAnswerMalformedJSON checks that a malformed answer names the
// key and carries its optional explanation.
func (s *wireSuite) TestValidateAnswerMalformedJSON(c *check.C) {
	value := ValidateAnswer{
		ContractVersion: ContractVersion,
		Explanation:     "must be an item name or ID",
		Key:             "item",
		Status:          StatusMalformed,
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"contract-version": 1,
		"status": "malformed",
		"key": "item",
		"explanation": "must be an item name or ID"
	}`)
}

// TestValidateAnswerMissingJSON checks that a missing answer names the absent
// key without an explanation.
func (s *wireSuite) TestValidateAnswerMissingJSON(c *check.C) {
	value := ValidateAnswer{
		ContractVersion: ContractVersion,
		Key:             "item",
		Status:          StatusMissing,
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"contract-version": 1,
		"status": "missing",
		"key": "item"
	}`)
}

// TestValidateAnswerNotAllowedJSON checks that a not-allowed answer names the
// key and carries its optional explanation.
func (s *wireSuite) TestValidateAnswerNotAllowedJSON(c *check.C) {
	value := ValidateAnswer{
		ContractVersion: ContractVersion,
		Explanation:     `cannot be used with "vault"`,
		Key:             "secret-ref",
		Status:          StatusNotAllowed,
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"contract-version": 1,
		"status": "not-allowed",
		"key": "secret-ref",
		"explanation": "cannot be used with \"vault\""
	}`)
}

// TestValidateAnswerValidJSON checks that a valid answer omits the key and
// explanation fields.
func (s *wireSuite) TestValidateAnswerValidJSON(c *check.C) {
	value := ValidateAnswer{
		ContractVersion: ContractVersion,
		Status:          StatusValid,
	}

	encoded, err := json.Marshal(value)
	c.Assert(err, check.IsNil)
	assertJSONMatches(c, encoded, `{
		"contract-version": 1,
		"status": "valid"
	}`)
}

// TestValidateRequestJSON checks that validate requests carry their version,
// request ID, context and selector using the handover's field names.
func (s *wireSuite) TestValidateRequestJSON(c *check.C) {
	input := []byte(`{
		"contract-version": 1,
		"request-id": "7f3a9c",
		"context": {
			"project-id": "42424242",
			"workshop": "dev",
			"workshop-id": "c0ffee",
			"slot": "registry-token"
		},
		"selector": {
			"account": "Canonical",
			"vault": "Development",
			"field": "token"
		}
	}`)

	var value ValidateRequest
	err := json.Unmarshal(input, &value)
	c.Assert(err, check.IsNil)
	c.Check(value, check.DeepEquals, ValidateRequest{
		ContractVersion: ContractVersion,
		Context: RequestContext{
			ProjectID:  "42424242",
			Slot:       "registry-token",
			Workshop:   "dev",
			WorkshopID: "c0ffee",
		},
		RequestID: "7f3a9c",
		Selector: map[string]any{
			"account": "Canonical",
			"vault":   "Development",
			"field":   "token",
		},
	})
}
