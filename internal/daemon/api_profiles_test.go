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

package daemon

import (
	"bytes"
	"net/http"
	"net/url"
	"os"

	"gopkg.in/check.v1"

	"github.com/canonical/workshop/internal/sdk"
	"github.com/canonical/workshop/internal/testutil"
)

func (s *apiSuite) profileCall(c *check.C, method, path string, body string, h ResponseFunc, pattern string, vars map[string]string) *resp {
	s.vars = vars
	req, err := s.createProjectsRequest(method, path, bytes.NewBufferString(body))
	c.Assert(err, check.IsNil)
	return h(apiCmd(pattern), req, nil).(*resp)
}

func (s *apiSuite) TestProfilesLifecycle(c *check.C) {
	s.daemon(c)
	s.d.Overlord().Loop()
	defer s.d.Overlord().Stop()

	rsp := s.profileCall(c, "GET", "/v1/profiles", "", v1GetProfiles, "/v1/profiles", nil)
	c.Check(rsp.Status, check.Equals, http.StatusOK)
	c.Check(rsp.Result, check.DeepEquals, []string{})

	rsp = s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","sdks":["test-sdk/latest"]}`, v1PostProfiles, "/v1/profiles", nil)
	c.Assert(rsp.Status, check.Equals, http.StatusOK, check.Commentf("%v", rsp.Result))
	info := rsp.Result.(ProfileInfo)
	c.Check(info.Name, check.Equals, "go")
	c.Check(info.Path, testutil.FileContains, "test-sdk")

	rsp = s.profileCall(c, "POST", "/v1/profiles", `{"name":"go"}`, v1PostProfiles, "/v1/profiles", nil)
	c.Check(rsp.Status, check.Equals, http.StatusBadRequest)
	rsp = s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","force":true}`, v1PostProfiles, "/v1/profiles", nil)
	c.Check(rsp.Status, check.Equals, http.StatusOK)
	rsp = s.profileCall(c, "POST", "/v1/profiles", `{"name":"../x"}`, v1PostProfiles, "/v1/profiles", nil)
	c.Check(rsp.Status, check.Equals, http.StatusBadRequest)

	rsp = s.profileCall(c, "GET", "/v1/profiles", "", v1GetProfiles, "/v1/profiles", nil)
	c.Check(rsp.Result, check.DeepEquals, []string{"go"})

	rsp = s.profileCall(c, "DELETE", "/v1/profiles/go", "", v1DeleteProfile, "/v1/profiles/{name}", map[string]string{"name": "go"})
	c.Check(rsp.Status, check.Equals, http.StatusOK)
	_, err := os.Stat(info.Path)
	c.Check(os.IsNotExist(err), check.Equals, true)

	rsp = s.profileCall(c, "DELETE", "/v1/profiles/go", "", v1DeleteProfile, "/v1/profiles/{name}", map[string]string{"name": "go"})
	c.Check(rsp.Status, check.Equals, http.StatusNotFound)
}

func (s *apiSuite) TestLaunchWithProfileAndRemoveInUse(c *check.C) {
	s.daemon(c)
	s.d.Overlord().Loop()
	defer s.d.Overlord().Stop()

	s.createWFile(c, "basic", basic)
	defer s.store.SetDownloadCallback(storeDownload(c))()

	rsp := s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","sdks":["test-sdk"]}`, v1PostProfiles, "/v1/profiles", nil)
	c.Assert(rsp.Status, check.Equals, http.StatusOK, check.Commentf("%v", rsp.Result))

	// The plan shows the merged definition without launching anything.
	vars := map[string]string{"id": s.project.ProjectId}
	s.vars = vars
	q := url.Values{"action": {"launch"}, "names": {"basic"}, "profiles": {"go"}}
	req, err := s.createProjectsRequest("GET", "/v1/projects/"+s.project.ProjectId+"/plan?"+q.Encode(), nil)
	c.Assert(err, check.IsNil)
	rsp = v1GetProjectPlan(apiCmd("/v1/projects/{id}/plan"), req, nil).(*resp)
	c.Assert(rsp.Status, check.Equals, http.StatusOK, check.Commentf("%v", rsp.Result))
	plan := rsp.Result.(Plan)
	c.Assert(plan.Definitions, check.HasLen, 1)
	c.Check(plan.Definitions[0], check.Matches, `(?s).*name: test-sdk.*profiles:\n\s*- go\n`)

	// An unknown profile is rejected before any change is made.
	s.runActionTest(c, []*bytes.Buffer{
		bytes.NewBufferString(`{"names":["basic"],"action":"launch","options":{"profiles":["missing"]}}`),
		bytes.NewBufferString(`{"names":["basic"],"action":"start","options":{"profiles":["go"]}}`),
		bytes.NewBufferString(`{"names":["basic"],"action":"launch","options":{"mode":"abort","profiles":["go"]}}`),
		bytes.NewBufferString(`{"names":["basic"],"action":"launch","options":{"profiles":["go"]}}`),
	}, []*expectedResp{
		{Type: ResponseTypeError, Status: http.StatusBadRequest, Message: `cannot launch "basic": cannot read profile "missing": profile not found`},
		{Type: ResponseTypeError, Status: http.StatusBadRequest, Message: `cannot start: "profiles" is only valid for launch and refresh actions`},
		{Type: ResponseTypeError, Status: http.StatusBadRequest, Message: `cannot launch: "profiles" cannot be used with mode "abort"`},
		{Type: ResponseTypeAsync, Status: http.StatusAccepted, Kind: "launch", Summary: `Launch "basic" workshop`},
	})

	wp, err := s.b.Workshop(s.ctx, "basic")
	c.Assert(err, check.IsNil)
	c.Check(wp.File.Profiles, check.DeepEquals, []string{"go"})
	c.Check(wp.File.Sdks, check.HasLen, 1)

	rsp = s.profileCall(c, "DELETE", "/v1/profiles/go", "", v1DeleteProfile, "/v1/profiles/{name}", map[string]string{"name": "go"})
	c.Check(rsp.Status, check.Equals, http.StatusBadRequest)
	c.Check(rsp.Result.(*errorResult).Message, check.Equals, `cannot remove profile "go": used by workshops: basic`)
}

func (s *apiSuite) TestRefreshRereadsStoredProfiles(c *check.C) {
	s.daemon(c)
	s.d.Overlord().Loop()
	defer s.d.Overlord().Stop()

	s.createWFile(c, "basic", basic)
	defer s.store.SetDownloadCallback(storeDownload(c))()

	rsp := s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","sdks":["test-sdk"]}`, v1PostProfiles, "/v1/profiles", nil)
	c.Assert(rsp.Status, check.Equals, http.StatusOK)

	s.runActionTest(c, []*bytes.Buffer{
		bytes.NewBufferString(`{"names":["basic"],"action":"launch","options":{"profiles":["go"]}}`),
	}, []*expectedResp{
		{Type: ResponseTypeAsync, Status: http.StatusAccepted, Kind: "launch", Summary: `Launch "basic" workshop`},
	})

	rsp = s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","sdks":["test-sdk","test-sdk-2"],"force":true}`, v1PostProfiles, "/v1/profiles", nil)
	c.Assert(rsp.Status, check.Equals, http.StatusOK)

	// Without --profile the stored list is used, and edits to it are picked up.
	s.runActionTest(c, []*bytes.Buffer{
		bytes.NewBufferString(`{"names":["basic"],"action":"refresh"}`),
	}, []*expectedResp{
		{Type: ResponseTypeAsync, Status: http.StatusAccepted, Kind: "refresh", Summary: `Refresh "basic" workshop`},
	})
	wp, err := s.b.Workshop(s.ctx, "basic")
	c.Assert(err, check.IsNil)
	c.Check(wp.File.Profiles, check.DeepEquals, []string{"go"})
	c.Check(wp.File.Sdks, check.HasLen, 2)

	// The profile is in use, so it cannot be removed.
	rsp = s.profileCall(c, "DELETE", "/v1/profiles/go", "", v1DeleteProfile, "/v1/profiles/{name}", map[string]string{"name": "go"})
	c.Assert(rsp.Status, check.Equals, http.StatusBadRequest)
}

func (s *apiSuite) TestRemoveProfileWhileLaunching(c *check.C) {
	s.daemon(c)
	s.d.Overlord().Loop()
	defer s.d.Overlord().Stop()

	s.createWFile(c, "basic", basic)
	defer s.store.SetDownloadCallback(storeDownload(c))()
	defer s.store.SetResolveCallback(sdk.FakeResolve(apiSuiteSdks))()

	rsp := s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","sdks":["test-sdk"]}`, v1PostProfiles, "/v1/profiles", nil)
	c.Assert(rsp.Status, check.Equals, http.StatusOK)

	// Whether the launch is still pending or already done, the profile is in use.
	rsp = s.profileCall(c, "POST", "/v1/projects/"+s.project.ProjectId+"/workshops",
		`{"names":["basic"],"action":"launch","options":{"profiles":["go"]}}`,
		v1PostProjectWorkshop, "/v1/projects/{id}/workshops", map[string]string{"id": s.project.ProjectId})
	c.Assert(rsp.Status, check.Equals, http.StatusAccepted, check.Commentf("%v", rsp.Result))

	rsp = s.profileCall(c, "DELETE", "/v1/profiles/go", "", v1DeleteProfile, "/v1/profiles/{name}", map[string]string{"name": "go"})
	c.Check(rsp.Status, check.Equals, http.StatusBadRequest)
	c.Check(rsp.Result.(*errorResult).Message, check.Equals, `cannot remove profile "go": used by workshops: basic`)
}

func (s *apiSuite) TestRefreshWithEmptyProfilesDetaches(c *check.C) {
	s.daemon(c)
	s.d.Overlord().Loop()
	defer s.d.Overlord().Stop()

	s.createWFile(c, "basic", basic)
	defer s.store.SetDownloadCallback(storeDownload(c))()

	rsp := s.profileCall(c, "POST", "/v1/profiles", `{"name":"go","sdks":["test-sdk"]}`, v1PostProfiles, "/v1/profiles", nil)
	c.Assert(rsp.Status, check.Equals, http.StatusOK)

	s.runActionTest(c, []*bytes.Buffer{
		bytes.NewBufferString(`{"names":["basic"],"action":"launch","options":{"profiles":["go"]}}`),
		bytes.NewBufferString(`{"names":["basic"],"action":"refresh","options":{"profiles":[]}}`),
	}, []*expectedResp{
		{Type: ResponseTypeAsync, Status: http.StatusAccepted, Kind: "launch", Summary: `Launch "basic" workshop`},
		{Type: ResponseTypeAsync, Status: http.StatusAccepted, Kind: "refresh", Summary: `Refresh "basic" workshop`},
	})

	wp, err := s.b.Workshop(s.ctx, "basic")
	c.Assert(err, check.IsNil)
	c.Check(wp.File.Profiles, check.HasLen, 0)
	c.Check(wp.File.Sdks, check.HasLen, 0)

	rsp = s.profileCall(c, "DELETE", "/v1/profiles/go", "", v1DeleteProfile, "/v1/profiles/{name}", map[string]string{"name": "go"})
	c.Check(rsp.Status, check.Equals, http.StatusOK)
}
