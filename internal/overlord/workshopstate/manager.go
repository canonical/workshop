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
	"time"

	"github.com/canonical/workshop/internal/logger"
	. "github.com/canonical/workshop/internal/overlord/handlersetup"
	"github.com/canonical/workshop/internal/overlord/state"
	"github.com/canonical/workshop/internal/sdk"
	"github.com/canonical/workshop/internal/workshop"
	lxdbackend "github.com/canonical/workshop/internal/workshop/lxd"
)

// WorkshopIdentity identifies a workshop within its owning project.
type WorkshopIdentity struct {
	// User is the username of the workshop's owner.
	User string

	// Project is the project containing the workshop.
	Project workshop.Project

	// Workshop is the workshop name within the project.
	Workshop string
}

type WorkshopManager struct {
	backend         workshop.Backend
	state           *state.State
	firewallChecker func(string) string

	vmsUnavailable error

	// profileReads counts launches and refreshes that read profiles while
	// the state is unlocked. Guarded by the state lock.
	profileReads int
}

var (
	snapshotCooldownTime = 1 * time.Hour // Time to wait before deleting unused snapshots.
)

func New(st *state.State, runner *state.TaskRunner) *WorkshopManager {
	manager := &WorkshopManager{
		state:           st,
		firewallChecker: lxdbackend.CheckBridgeFirewall,
	}

	st.Lock()
	manager.backend = workshop.WorkshopBackend(st)
	st.Unlock()

	runner.AddHandler("download-base", OnDo(manager.doDownloadBase), nil)
	runner.AddHandler("create-workshop", OnDo(manager.doConstructWorkshop), OnUndo(manager.doRemoveWorkshop))
	runner.AddHandler("rebuild-workshop", OnDo(manager.doConstructWorkshop), OnUndo(manager.undoRebuildWorkshop))
	runner.AddHandler("start-workshop", OnDo(manager.doStart), OnUndo(manager.doStop))
	runner.AddHandler("stop-workshop", OnDo(manager.doStop), OnUndo(manager.doStart))
	runner.AddHandler("remove-workshop", OnDo(manager.doRemoveWorkshop), nil)
	runner.AddHandler("expand-workshop-disk", OnDo(manager.doExpandWorkshopDisk), nil)
	runner.AddHandler("configure-timezone", OnDo(manager.doConfigureTimezone), nil)
	runner.AddHandler("mount-project", OnDo(manager.doMountProject), OnUndo(manager.undoMountProject))
	runner.AddHandler("create-workshop-storage", OnDo(manager.doCreateWorkshopStorage), OnUndo(manager.doRemoveWorkshopStorage))
	runner.AddHandler("remove-workshop-storage", OnDo(manager.doRemoveWorkshopStorage), nil)
	runner.AddHandler("remove-workshop-stash", OnDo(manager.doRemoveWorkshopStash), nil)
	runner.AddHandler("stash-workshop", OnDo(manager.doStashWorkshop), OnUndo(manager.undoStashWorkshop))
	runner.AddHandler("create-state-storage", OnDo(manager.doCreateStateStorage), OnUndo(manager.doRemoveStateStorage))
	runner.AddHandler("remove-state-storage", OnDo(manager.doRemoveStateStorage), nil)

	runner.AddCleanup("create-workshop", manager.doDeleteUnusedSnapshots)
	runner.AddCleanup("remove-workshop", manager.doDeleteUnusedSnapshots)
	runner.AddCleanup("stash-workshop", manager.doDeleteUnusedSnapshots)
	runner.AddCleanup("remove-workshop-stash", manager.doDeleteUnusedSnapshots)

	return manager
}

func (w *WorkshopManager) SetVMsUnavailable(reason error) {
	w.vmsUnavailable = reason
}

func (m *WorkshopManager) StartUp() error {
	if msg := m.firewallChecker(lxdbackend.NetworkBridgeName); msg != "" {
		logger.Noticef("WARNING: %s", msg)
		m.state.Lock()
		m.state.Warnf("%s", msg)
		m.state.Unlock()
	}
	return nil
}

func (w *WorkshopManager) Ensure() error {
	return nil
}

func FakeSnapshotCooldownTime(t time.Duration) (restore func()) {
	old := snapshotCooldownTime
	snapshotCooldownTime = t
	return func() {
		snapshotCooldownTime = old
	}
}

// Project finds an existing project with the given ID.
func (w *WorkshopManager) Project(ctx context.Context, pId string) (workshop.Project, error) {
	user, ok := ctx.Value(workshop.ContextUser).(string)
	if !ok {
		return workshop.Project{}, fmt.Errorf("context key %s not found", workshop.ContextUser)
	}

	projects, err := w.backend.Projects(ctx)
	if err != nil {
		return workshop.Project{}, err
	}

	idx := slices.IndexFunc(projects[user], func(p workshop.Project) bool { return p.ProjectId == pId })
	if idx == -1 {
		return workshop.Project{}, fmt.Errorf("project %q not found", pId)
	}
	return projects[user][idx], nil
}

// Loads a workshop, the state must be locked (even if it is not currently
// used) to facilitate future `workshop warnings`.
func (w *WorkshopManager) Workshop(ctx context.Context, name, pId string) (*workshop.Workshop, error) {
	// project-id must be in the context for this query
	pCtx := context.WithValue(ctx, workshop.ContextProjectId, pId)

	workshop, err := w.backend.Workshop(pCtx, name)
	if err != nil {
		return nil, err
	}

	return workshop, nil
}

// ResolveWorkshopInstanceID finds the workshop with the specified backend
// instance identifier. It returns nil without an error if the identifier is
// empty or unknown, or ctx leaves both the user and vsock CID unspecified, or
// the resulting workshop doesn't match the given user or vsock CID.
func (w *WorkshopManager) ResolveWorkshopInstanceID(
	ctx context.Context,
	instanceID string,
) (*WorkshopIdentity, error) {
	searchCtx := ctx
	user, hasUser := ctx.Value(workshop.ContextWorkshopUser).(string)
	if hasUser {
		searchCtx = context.WithValue(searchCtx, workshop.ContextUser, user)
	} else {
		_, hasUser = ctx.Value(workshop.ContextUser).(string)
	}

	cid, hasCID := ctx.Value(workshop.ContextVsockCID).(uint32)

	if instanceID == "" || (!hasUser && !hasCID) {
		return nil, nil
	}

	// We ask for all projects, but only get one if the user is known.
	allProjects, err := w.backend.Projects(searchCtx)
	if err != nil {
		return nil, err
	}

	for user, projects := range allProjects {
		userCtx := context.WithValue(ctx, workshop.ContextUser, user)
		for _, project := range projects {
			projectCtx := context.WithValue(
				userCtx,
				workshop.ContextProjectId,
				project.ProjectId,
			)
			workshops, err := w.backend.ProjectWorkshops(projectCtx)
			if err != nil {
				return nil, fmt.Errorf(
					"cannot list workshops for project %q: %w",
					project.ProjectId,
					err,
				)
			}

			for _, candidate := range workshops {
				if candidate.InstanceID != instanceID || (hasUser && candidate.User != user) || (hasCID && candidate.VsockContextID != cid) {
					continue
				}
				return &WorkshopIdentity{
					User:     user,
					Project:  project,
					Workshop: candidate.Name,
				}, nil
			}
		}
	}

	return nil, nil
}

// Returns latest file for a workshop. The state must be locked, as listing
// projects can update project metadata.
func (w *WorkshopManager) WorkshopFile(ctx context.Context, name, pId string) (*workshop.File, error) {
	p, err := w.Project(ctx, pId)
	if err != nil {
		return nil, err
	}

	username, ok := ctx.Value(workshop.ContextUser).(string)
	if !ok {
		return nil, fmt.Errorf("context key user not found")
	}
	store, err := workshop.NewProfileStore(username)
	if err != nil {
		return nil, err
	}
	pCtx := context.WithValue(ctx, workshop.ContextProjectId, pId)
	return p.ReadDeployedWorkshop(pCtx, w.backend, store, name)
}

// Returns all workshop files for a project. The state must be locked, as
// listing projects can update project metadata.
func (w *WorkshopManager) WorkshopFiles(ctx context.Context, pId string) (map[string]string, error) {
	p, err := w.Project(ctx, pId)
	if err != nil {
		return nil, err
	}

	files, err := p.ReadWorkshops()
	if err != nil {
		return files, &WorkshopFileError{err}
	}
	return files, nil
}

// WorkshopFileError wraps errors related to invalid workshop definitions or file locations.
type WorkshopFileError struct {
	err error
}

func (e *WorkshopFileError) Error() string {
	return e.err.Error()
}

func (e *WorkshopFileError) Unwrap() error {
	return e.err
}

// Loads all existing workshops for a project, the state must be locked (even
// if it is not currently used) to facilitate future `workshop warnings`.
func (w *WorkshopManager) Workshops(ctx context.Context, pId string) ([]*workshop.Workshop, error) {
	// project-id must be in the context for this query
	pCtx := context.WithValue(ctx, workshop.ContextProjectId, pId)

	workshops, err := w.backend.ProjectWorkshops(pCtx)
	if err != nil {
		return nil, err
	}

	return workshops, nil
}

// Returns the current snapshot format revision.
func (w *WorkshopManager) FormatRevision() sdk.Revision {
	return w.backend.FormatRevision()
}
