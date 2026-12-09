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
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/user"

	"gopkg.in/check.v1"

	"github.com/canonical/workshop/internal/osutil"
	"github.com/canonical/workshop/internal/workshop"
)

type workshopProfile struct {
	BaseWorkshopSuite
	prjId          string
	userDataDir    string
	restoreUserEnv func()
}

var _ = check.Suite(&workshopProfile{})

func (m *workshopProfile) SetUpTest(c *check.C) {
	m.BaseWorkshopSuite.SetUpTest(c)
	m.prjId = "42424242"

	usr := &user.User{HomeDir: c.MkDir()}
	m.restoreUserEnv = osutil.FakeCurrentUserAndEnv(func() (*user.User, map[string]string, error) {
		return usr, map[string]string{}, nil
	})
	m.userDataDir = workshop.UserDataRootDir(usr.HomeDir, nil)
}

func (m *workshopProfile) TearDownTest(c *check.C) {
	m.restoreUserEnv()
	m.BaseWorkshopSuite.TearDownTest(c)
}

func (m *workshopProfile) TestCreateProfile(c *check.C) {
	cmd := &CmdCreateProfile{root: &CmdRoot{}, sdks: []string{"opencode", "node/24", "try-gopls"}}
	err := cmd.Run(nil, []string{"my-toolkit"})
	c.Assert(err, check.IsNil)

	path := workshop.ProfilePath(m.userDataDir, "my-toolkit")
	c.Check(m.stdout.String(), check.Equals, fmt.Sprintf("\"my-toolkit\" workshop profile created at %s\n", path))
	content, err := os.ReadFile(path)
	c.Assert(err, check.IsNil)
	c.Check(string(content), check.Equals, `name: my-toolkit
sdks:
  - name: opencode
  - name: node
    channel: 24/stable
  - name: try-gopls
`)

	err = cmd.Run(nil, []string{"my-toolkit"})
	c.Check(err, check.ErrorMatches, `cannot create profile "my-toolkit": ".*/my-toolkit.yaml" already exists`)
}

func (m *workshopProfile) TestCreateProfileInvalid(c *check.C) {
	for _, test := range []struct {
		name string
		sdks []string
		err  string
	}{
		{"p", []string{"project-linter"}, `cannot create profile "p": profile cannot include "project-linter" SDK`},
		{"p", []string{"sketch"}, `cannot create profile "p": profile cannot include "sketch" SDK`},
		{"p", []string{"node/1.0/bad"}, `"node" SDK: invalid risk "bad" in channel "1.0/bad"`},
		{"My-Toolkit", nil, `invalid profile name "My-Toolkit": .*`},
	} {
		cmd := &CmdCreateProfile{root: &CmdRoot{}, sdks: test.sdks}
		err := cmd.Run(nil, []string{test.name})
		c.Check(err, check.ErrorMatches, test.err)
	}
	c.Check(workshop.ProfilesDir(m.userDataDir), check.Not(checkExists))
}

var checkExists check.Checker = &existsChecker{&check.CheckerInfo{Name: "exists", Params: []string{"path"}}}

type existsChecker struct{ *check.CheckerInfo }

func (e *existsChecker) Check(params []any, names []string) (bool, string) {
	_, err := os.Stat(params[0].(string))
	return err == nil, ""
}

func (m *workshopProfile) TestLaunchPlan(c *check.C) {
	cmd := &CmdLaunch{root: &CmdRoot{}}
	n := 0
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		n++
		switch n {
		case 1:
			c.Assert(r.URL.Path, check.Equals, "/v1/projects")
			fmt.Fprintf(w, `{"type": "sync", "result": {"id":"%s","path":"/tmp"}}`, m.prjId)
		case 2, 3:
			name := []string{"ws", "ws-1"}[n-2]
			c.Check(r.Method, check.Equals, "GET")
			c.Assert(r.URL.Path, check.Equals, fmt.Sprintf("/v1/projects/%s/workshops/%s/plan", m.prjId, name))
			c.Check(r.URL.Query(), check.DeepEquals, url.Values{"action": {"launch"}, "profiles": {"a,b"}})
			fmt.Fprintf(w, `{"type": "sync", "result": "name: %s\nprofiles:\n    - a\n    - b\n"}`, name)
		default:
			c.Errorf("expected 3 calls, now on %d", n)
		}
	})

	command := cmd.Command()
	c.Assert(command.ParseFlags([]string{"--plan", "--profile=a", "--profile", "b"}), check.IsNil)
	err := cmd.Run(command, []string{"ws", "ws-1"})
	c.Assert(err, check.IsNil)
	c.Check(m.stdout.String(), check.Equals, "name: ws\nprofiles:\n    - a\n    - b\n---\nname: ws-1\nprofiles:\n    - a\n    - b\n")
}

func (m *workshopProfile) TestLaunchProfiles(c *check.C) {
	cmd := &CmdLaunch{root: &CmdRoot{}}
	n := 0
	m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
		n++
		switch n {
		case 1:
			fmt.Fprintf(w, `{"type": "sync", "result": {"id":"%s","path":"/tmp"}}`, m.prjId)
		case 2:
			c.Assert(r.URL.Path, check.Equals, fmt.Sprintf("/v1/projects/%s/workshops", m.prjId))
			c.Check(DecodedRequestBody(c, r), check.DeepEquals, map[string]any{"action": "launch",
				"names": []any{"ws"}, "options": map[string]any{"mode": "transactional", "profiles": []any{"my-toolkit", "go"}}})
			w.WriteHeader(202)
			fmt.Fprintln(w, `{"type":"async", "change": "42", "status-code": 202}`)
		case 3:
			fmt.Fprintln(w, mockReadyChangeJSON)
		default:
			c.Errorf("expected 3 calls, now on %d", n)
		}
	})

	command := cmd.Command()
	c.Assert(command.ParseFlags([]string{"--profile=my-toolkit,go"}), check.IsNil)
	err := cmd.Run(command, []string{"ws"})
	c.Assert(err, check.IsNil)
}

func (m *workshopProfile) TestRefreshProfiles(c *check.C) {
	for _, test := range []struct {
		args     []string
		profiles any
	}{
		{nil, nil},
		{[]string{"--profile="}, []any{}},
		{[]string{"--profile=go"}, []any{"go"}},
	} {
		cmd := &CmdRefresh{root: &CmdRoot{}}
		n := 0
		m.RedirectClientToTestServer(func(w http.ResponseWriter, r *http.Request) {
			n++
			switch n {
			case 1:
				fmt.Fprintf(w, `{"type": "sync", "result": {"id":"%s","path":"/tmp"}}`, m.prjId)
			case 2:
				options := map[string]any{"mode": "transactional", "refresh-option": "update"}
				if test.profiles != nil {
					options["profiles"] = test.profiles
				}
				c.Check(DecodedRequestBody(c, r)["options"], check.DeepEquals, options, check.Commentf("%v", test.args))
				w.WriteHeader(202)
				fmt.Fprintln(w, `{"type":"async", "change": "42", "status-code": 202}`)
			case 3:
				fmt.Fprintln(w, mockReadyChangeJSON)
			default:
				c.Errorf("expected 3 calls, now on %d", n)
			}
		})

		command := cmd.Command()
		c.Assert(command.ParseFlags(test.args), check.IsNil)
		err := cmd.Run(command, []string{"ws"})
		c.Assert(err, check.IsNil)
	}
}
