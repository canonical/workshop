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
	"gopkg.in/check.v1"
)

// requestSuite tests the request types a provider receives.
type requestSuite struct{}

var _ = check.Suite(&requestSuite{})

// TestRequestIDStringIsStable checks that equal request IDs, however they
// were built, give the same string.
func (s *requestSuite) TestRequestIDStringIsStable(c *check.C) {
	received := RequestID("7f3a9c")
	stored := RequestID(string([]byte{'7', 'f', '3', 'a', '9', 'c'}))

	c.Check(received.String(), check.Equals, stored.String())
}
