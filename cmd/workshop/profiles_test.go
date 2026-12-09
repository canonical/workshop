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

package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"gopkg.in/check.v1"
)

type workshopProfiles struct {
	BaseWorkshopSuite
}

var _ = check.Suite(&workshopProfiles{})

func (m *workshopProfiles) TestProfilesList(c *check.C) {
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		c.Check(r.Method, check.Equals, "GET")
		c.Check(r.URL.Path, check.Equals, "/v1/profiles")
		fmt.Fprintln(w, `{"type": "sync", "result": ["default","go"]}`)
	})

	cmd := (&CmdRoot{}).Command()
	cmd.SetArgs([]string{"profiles"})
	c.Assert(cmd.Execute(), check.IsNil)
	c.Check(m.stdout.String(), check.Equals, "default\ngo\n")
}

func (m *workshopProfiles) TestProfilesEmpty(c *check.C) {
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"type": "sync", "result": []}`)
	})

	cmd := (&CmdRoot{}).Command()
	cmd.SetArgs([]string{"profiles"})
	c.Assert(cmd.Execute(), check.IsNil)
	c.Check(m.stdout.String(), check.Equals, "")
	c.Check(m.stderr.String(), check.Equals, "No profiles found.\n")
}

func (m *workshopProfiles) TestCreateProfile(c *check.C) {
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		c.Check(r.Method, check.Equals, "POST")
		c.Check(r.URL.Path, check.Equals, "/v1/profiles")
		var body map[string]any
		c.Assert(json.NewDecoder(r.Body).Decode(&body), check.IsNil)
		c.Check(body, check.DeepEquals, map[string]any{
			"name":  "go",
			"sdks":  []any{"opencode", "node/24"},
			"force": true,
		})
		fmt.Fprintln(w, `{"type": "sync", "result": {"name":"go","path":"/home/u/.local/share/workshop/profiles/go.yaml"}}`)
	})

	cmd := (&CmdRoot{}).Command()
	cmd.SetArgs([]string{"create-profile", "--sdks=opencode,node/24", "--force", "go"})
	c.Assert(cmd.Execute(), check.IsNil)
	c.Check(m.stdout.String(), check.Equals, "\"go\" workshop profile created at /home/u/.local/share/workshop/profiles/go.yaml\n")
}

func (m *workshopProfiles) TestRemoveProfileInUse(c *check.C) {
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		c.Check(r.Method, check.Equals, "DELETE")
		c.Check(r.URL.Path, check.Equals, "/v1/profiles/go")
		w.WriteHeader(400)
		fmt.Fprintln(w, `{"type": "error", "status-code": 400, "result": {"message": "cannot remove profile \"go\": used by workshops: dev"}}`)
	})

	cmd := (&CmdRoot{}).Command()
	cmd.SetArgs([]string{"remove-profile", "go"})
	err := cmd.Execute()
	c.Assert(err, check.ErrorMatches, `cannot remove profile "go": used by workshops: dev`)
}

func (m *workshopProfiles) TestLaunchPlan(c *check.C) {
	n := 0
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		n++
		switch n {
		case 1:
			fmt.Fprintln(w, `{"type": "sync", "result": {"id":"42424242","path":"/p"}}`)
		case 2:
			c.Check(r.Method, check.Equals, "GET")
			c.Check(r.URL.Path, check.Equals, "/v1/projects/42424242/plan")
			c.Check(r.URL.Query().Get("action"), check.Equals, "launch")
			c.Check(r.URL.Query().Get("names"), check.Equals, "a,b")
			c.Check(r.URL.Query().Get("profiles"), check.Equals, "go,tools")
			fmt.Fprintln(w, `{"type": "sync", "result": {"definitions": ["name: a\n","name: b\n"]}}`)
		default:
			c.Errorf("unexpected call %d", n)
		}
	})

	cmd := (&CmdRoot{}).Command()
	cmd.SetArgs([]string{"launch", "--plan", "--profile=go,tools", "a", "b"})
	c.Assert(cmd.Execute(), check.IsNil)
	c.Check(m.stdout.String(), check.Equals, "name: a\n---\nname: b\n")
	c.Check(n, check.Equals, 2)
}

func (m *workshopProfiles) TestProfileFlagIncompatibleWithResume(c *check.C) {
	for _, command := range []string{"launch", "refresh"} {
		cmd := (&CmdRoot{}).Command()
		cmd.SetArgs([]string{command, "--abort", "--profile=go", "a"})
		c.Check(cmd.Execute(), check.ErrorMatches, `.*if any flags in the group \[abort profile\] are set none of the others can be.*`)
	}
}
