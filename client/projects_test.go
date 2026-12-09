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

package client_test

import (
	"io"

	"gopkg.in/check.v1"

	"github.com/canonical/workshop/client"
)

func (cs *clientSuite) TestClientProjects(c *check.C) {
	cs.rsp = `{"type": "sync", "result":
			[{"id":   "42ws42ws","path": "/home/francua/workshop"},{"id":"34hg34gh",
			"path": "/home/francua/test"}]}`
	prjs, err := cs.cli.Projects()
	c.Assert(err, check.IsNil)
	c.Assert(prjs, check.DeepEquals, []client.Project{{"42ws42ws", "/home/francua/workshop"}, {"34hg34gh", "/home/francua/test"}})
	c.Check(cs.req.Method, check.Equals, "GET")
}

func (cs *clientSuite) TestClientProject(c *check.C) {
	cs.rsp = `{"type": "sync", "result": {
			"id":   "42ws42ws",
			"path": "/home/francua/workshop"}
		  }`
	prj, err := cs.cli.Project("/home/francua/workshop")
	c.Assert(err, check.IsNil)
	c.Assert(prj, check.DeepEquals, &client.Project{"42ws42ws", "/home/francua/workshop"})
	c.Check(cs.req.Method, check.Equals, "POST")

	body, err := io.ReadAll(cs.req.Body)
	c.Assert(err, check.IsNil)

	c.Assert(string(body), check.Equals, "{\"path\":\"/home/francua/workshop\"}\n")
}

func (cs *clientSuite) TestClientLaunch(c *check.C) {
	cs.rsp = `{"type": "async", "status-code": 202, "change": "24"}`

	id, err := cs.cli.Launch("42ws42ws", []string{"ws"}, "transactional", true, nil)

	c.Check(cs.req.Method, check.Equals, "POST")
	c.Assert(id, check.Equals, "24")
	c.Assert(err, check.IsNil)

	body, err := io.ReadAll(cs.req.Body)
	c.Assert(err, check.IsNil)

	c.Assert(string(body), check.Matches, `{"names":\["ws"\],"action":"launch","options":{"mode":"transactional","verbose":true}}\n`)
}

func (cs *clientSuite) TestClientRefresh(c *check.C) {
	cs.rsp = `{"type": "async", "status-code": 202, "change": "24"}`

	id, err := cs.cli.Refresh("42ws42ws", []string{"ws"}, "transactional", "update", false, nil)

	c.Check(cs.req.Method, check.Equals, "POST")
	c.Assert(id, check.Equals, "24")
	c.Assert(err, check.IsNil)

	body, err := io.ReadAll(cs.req.Body)
	c.Assert(err, check.IsNil)

	c.Assert(string(body), check.Matches, `{"names":\["ws"\],"action":"refresh","options":{"mode":"transactional","refresh-option":"update"}}\n`)
}

func (cs *clientSuite) TestClientWorkshopPlan(c *check.C) {
	for _, test := range []struct {
		profiles *[]string
		query    string
	}{
		{nil, "action=refresh"},
		{&[]string{}, "action=refresh&profiles="},
		{&[]string{"a", "b"}, "action=refresh&profiles=a%2Cb"},
	} {
		cs.rsp = `{"type": "sync", "result": "name: ws\n"}`

		plan, err := cs.cli.WorkshopPlan("42ws42ws", "ws", "refresh", test.profiles)
		c.Assert(err, check.IsNil)
		c.Check(plan, check.Equals, "name: ws\n")
		c.Check(cs.req.Method, check.Equals, "GET")
		c.Check(cs.req.URL.Path, check.Equals, "/v1/projects/42ws42ws/workshops/ws/plan")
		c.Check(cs.req.URL.RawQuery, check.Equals, test.query)
	}
}

func (cs *clientSuite) TestClientRestore(c *check.C) {
	cs.rsp = `{"type": "async", "status-code": 202, "change": "24"}`

	id, err := cs.cli.Restore("42ws42ws", []string{"ws"}, false)

	c.Check(cs.req.Method, check.Equals, "POST")
	c.Assert(id, check.Equals, "24")
	c.Assert(err, check.IsNil)

	body, err := io.ReadAll(cs.req.Body)
	c.Assert(err, check.IsNil)

	c.Assert(string(body), check.Matches, `{"names":\["ws"\],"action":"refresh","options":{"mode":"transactional","refresh-option":"restore"}}\n`)
}

func (cs *clientSuite) TestClientStart(c *check.C) {
	cs.rsp = `{"type": "async", "status-code": 202, "change": "24"}`

	id, err := cs.cli.Start("42ws42ws", []string{"ws"})

	c.Check(cs.req.Method, check.Equals, "POST")
	c.Assert(id, check.Equals, "24")
	c.Assert(err, check.IsNil)

	body, err := io.ReadAll(cs.req.Body)
	c.Assert(err, check.IsNil)

	c.Assert(string(body), check.Matches, `{"names":\["ws"\],"action":"start"}\n`)
}

func (cs *clientSuite) TestClientStop(c *check.C) {
	cs.rsp = `{"type": "async", "status-code": 202, "change": "24"}`

	id, err := cs.cli.Stop("42ws42ws", []string{"ws"})

	c.Check(cs.req.Method, check.Equals, "POST")
	c.Assert(id, check.Equals, "24")
	c.Assert(err, check.IsNil)

	body, err := io.ReadAll(cs.req.Body)
	c.Assert(err, check.IsNil)

	c.Assert(string(body), check.Matches, `{"names":\["ws"\],"action":"stop"}\n`)
}
