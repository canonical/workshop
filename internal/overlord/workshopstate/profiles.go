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

package workshopstate

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/canonical/workshop/internal/overlord/handlersetup"
	"github.com/canonical/workshop/internal/workshop"
)

func profileStore(ctx context.Context) (*workshop.ProfileStore, string, error) {
	username, ok := ctx.Value(workshop.ContextUser).(string)
	if !ok {
		return nil, "", fmt.Errorf("context key user not found")
	}
	store, err := workshop.NewProfileStore(username)
	return store, username, err
}

// Profiles lists the names of the caller's profiles.
func (w *WorkshopManager) Profiles(ctx context.Context) ([]string, error) {
	store, _, err := profileStore(ctx)
	if err != nil {
		return nil, err
	}
	return store.List()
}

// CreateProfile writes a profile for the caller and returns its path.
func (w *WorkshopManager) CreateProfile(ctx context.Context, name string, sdks []string, force bool) (string, error) {
	store, _, err := profileStore(ctx)
	if err != nil {
		return "", err
	}
	file, err := workshop.NewProfileFile(name, sdks)
	if err != nil {
		return "", fmt.Errorf("cannot create profile %q: %w", name, err)
	}
	return store.Create(file, force)
}

// RemoveProfile deletes a profile unless a workshop of the caller uses it. The
// state must be locked.
func (w *WorkshopManager) RemoveProfile(ctx context.Context, name string) error {
	store, username, err := profileStore(ctx)
	if err != nil {
		return err
	}
	if err := workshop.ValidateProfileName(name); err != nil {
		return fmt.Errorf("cannot remove profile %q: %w", name, err)
	}
	if ok, err := store.Exists(name); err != nil {
		return err
	} else if !ok {
		return fmt.Errorf("cannot remove profile %q: %w", name, workshop.ErrProfileNotFound)
	}

	if w.profileReads > 0 {
		return fmt.Errorf("cannot remove profile %q: a launch or refresh is reading profiles, try again", name)
	}

	projects, err := w.backend.Projects(ctx)
	if err != nil {
		return fmt.Errorf("cannot remove profile %q: %w", name, err)
	}
	var users []string
	for _, project := range projects[username] {
		pCtx := context.WithValue(ctx, workshop.ContextProjectId, project.ProjectId)
		workshops, err := w.backend.ProjectWorkshops(pCtx)
		if err != nil {
			return fmt.Errorf("cannot remove profile %q: cannot list workshops of project %q: %w", name, project.ProjectId, err)
		}
		for _, ws := range workshops {
			if ws.File != nil && slices.Contains(ws.File.Profiles, name) {
				users = append(users, ws.Name)
			}
		}
	}
	users = append(users, w.pendingProfileUsers(username, name)...)
	if len(users) > 0 {
		users = slices.Compact(slices.Sorted(slices.Values(users)))
		return fmt.Errorf("cannot remove profile %q: used by workshops: %s", name, strings.Join(users, ", "))
	}
	return store.Remove(name)
}

// pendingProfileUsers lists the workshops of the user that unfinished launch
// and refresh changes are about to build with the profile.
func (w *WorkshopManager) pendingProfileUsers(username, profile string) []string {
	var users []string
	for _, chg := range w.state.Changes() {
		if chg.IsReady() || (chg.Kind() != "launch" && chg.Kind() != "refresh") {
			continue
		}
		var user string
		if err := chg.Get("user", &user); err != nil || user != username {
			continue
		}
		for _, t := range chg.Tasks() {
			var name string
			if err := t.Get("workshop", &name); err != nil {
				continue
			}
			// A paused refresh can still be aborted, which restores the old
			// definition and needs its profiles.
			for _, age := range []handlersetup.Age{handlersetup.NewWorkshop, handlersetup.OldWorkshop} {
				file, err := handlersetup.WorkshopFile(chg, name, age)
				if err == nil && slices.Contains(file.Profiles, profile) {
					users = append(users, name)
				}
			}
		}
	}
	return users
}
