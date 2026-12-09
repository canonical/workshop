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

package client

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strings"
)

// ProfileInfo describes a created profile.
type ProfileInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Profiles lists the names of the user's profiles.
func (client *Client) Profiles() ([]string, error) {
	var names []string
	if _, err := client.doSync("GET", "/v1/profiles", nil, nil, nil, &names); err != nil {
		return nil, err
	}
	return names, nil
}

// CreateProfile creates a profile with the given SDKs.
func (client *Client) CreateProfile(name string, sdks []string, force bool) (*ProfileInfo, error) {
	postData := struct {
		Name  string   `json:"name"`
		Sdks  []string `json:"sdks,omitempty"`
		Force bool     `json:"force,omitempty"`
	}{name, sdks, force}

	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(postData); err != nil {
		return nil, err
	}

	var info ProfileInfo
	if _, err := client.doSync("POST", "/v1/profiles", nil, nil, &body, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// RemoveProfile deletes a profile that no workshop uses.
func (client *Client) RemoveProfile(name string) error {
	_, err := client.doSync("DELETE", "/v1/profiles/"+url.PathEscape(name), nil, nil, nil, nil)
	return err
}

// Plan returns the merged definitions, one YAML document per workshop, that
// launch or refresh would use.
func (client *Client) Plan(projectId, action string, names, profiles []string) ([]string, error) {
	query := url.Values{}
	query.Set("action", action)
	query.Set("names", strings.Join(names, ","))
	if profiles != nil {
		query.Set("profiles", strings.Join(profiles, ","))
	}

	var plan struct {
		Definitions []string `json:"definitions"`
	}
	if _, err := client.doSync("GET", "/v1/projects/"+projectId+"/plan", query, nil, nil, &plan); err != nil {
		return nil, err
	}
	return plan.Definitions, nil
}
