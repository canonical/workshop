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
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/canonical/workshop/internal/workshop"
)

// ProfileCreateRequest describes a profile to create.
type ProfileCreateRequest struct {
	Name  string   `json:"name"`
	Sdks  []string `json:"sdks,omitempty"`
	Force bool     `json:"force,omitempty"`
}

// ProfileInfo describes a created profile.
type ProfileInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Plan holds merged workshop definitions as YAML documents.
type Plan struct {
	Definitions []string `json:"definitions"`
}

func profileErrorResponse(err error) Response {
	switch {
	case errors.Is(err, workshop.ErrProfileNotFound):
		return statusNotFound("%w", err)
	default:
		return statusBadRequest("%w", err)
	}
}

func v1GetProfiles(c *Command, r *http.Request, _ *userState) Response {
	profiles, err := c.d.overlord.WorkshopManager().Profiles(r.Context())
	if err != nil {
		return statusInternalError("cannot list profiles: %w", err)
	}
	if profiles == nil {
		profiles = []string{}
	}
	return SyncResponse(profiles, http.StatusOK)
}

func v1PostProfiles(c *Command, r *http.Request, _ *userState) Response {
	var req ProfileCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return statusBadRequest("cannot decode data from request body: %w", err)
	}
	path, err := c.d.overlord.WorkshopManager().CreateProfile(r.Context(), req.Name, req.Sdks, req.Force)
	if err != nil {
		return profileErrorResponse(err)
	}
	return SyncResponse(ProfileInfo{Name: req.Name, Path: path}, http.StatusOK)
}

func v1DeleteProfile(c *Command, r *http.Request, _ *userState) Response {
	name := muxVars(r)["name"]

	st := c.d.overlord.State()
	st.Lock()
	defer st.Unlock()

	if err := c.d.overlord.WorkshopManager().RemoveProfile(r.Context(), name); err != nil {
		return profileErrorResponse(err)
	}
	return SyncResponse(nil, http.StatusOK)
}

func v1GetProjectPlan(c *Command, r *http.Request, _ *userState) Response {
	projectId := muxVars(r)["id"]
	query := r.URL.Query()

	action := query.Get("action")
	if action != "launch" && action != "refresh" {
		return statusBadRequest(`cannot plan: "action" must be "launch" or "refresh"`)
	}
	var names, profiles []string
	if v := query.Get("names"); v != "" {
		names = strings.Split(v, ",")
	}
	if query.Has("profiles") {
		profiles = []string{}
		if v := query.Get("profiles"); v != "" {
			profiles = strings.Split(v, ",")
		}
	}
	if len(names) == 0 {
		return statusBadRequest("cannot plan: no workshop names provided")
	}

	st := c.d.overlord.State()
	st.Lock()
	defer st.Unlock()

	mgr := c.d.overlord.WorkshopManager()
	project, err := mgr.Project(r.Context(), projectId)
	if err != nil {
		return statusBadRequest("%w", err)
	}
	files, err := mgr.PlanDefinitions(r.Context(), project, names, profiles, action == "refresh")
	if err != nil {
		return statusBadRequest("%w", err)
	}

	plan := Plan{Definitions: make([]string, 0, len(files))}
	for _, file := range files {
		data, err := workshop.MarshalFile(file)
		if err != nil {
			return statusInternalError("cannot plan %q: %w", file.Name, err)
		}
		plan.Definitions = append(plan.Definitions, string(data))
	}
	return SyncResponse(plan, http.StatusOK)
}
