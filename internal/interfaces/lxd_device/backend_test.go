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

package lxd_device

import (
	"errors"

	lxd "github.com/canonical/lxd/client"
	"github.com/canonical/lxd/shared/api"
	"gopkg.in/check.v1"

	"github.com/canonical/workshop/internal/fsutil"
	"github.com/canonical/workshop/internal/workshop"
)

type mountCommandServer struct {
	lxd.InstanceServer
	status    api.StatusCode
	commands  [][]string
	err       error
	statusErr error
}

func (s *mountCommandServer) GetInstance(_ string) (*api.Instance, string, error) {
	if s.statusErr != nil {
		return nil, "", s.statusErr
	}
	return &api.Instance{StatusCode: s.status}, "", nil
}
func (s *mountCommandServer) ExecInstance(_ string, request api.InstanceExecPost, _ *lxd.InstanceExecArgs) (lxd.Operation, error) {
	s.commands = append(s.commands, request.Command)
	if s.err != nil {
		return nil, s.err
	}
	return mountCommandOperation{}, nil
}

type mountCommandOperation struct {
	lxd.Operation
}

func (mountCommandOperation) Wait() error { return nil }
func (mountCommandOperation) Get() api.Operation {
	return api.Operation{Metadata: map[string]any{"return": float64(0)}}
}

type mountBackendSuite struct{}

var _ = check.Suite(mountBackendSuite{})

func (mountBackendSuite) TestRemoveMountsRunning(c *check.C) {
	conn := &mountCommandServer{status: api.Running}
	fs := fsutil.NewBasePathFs(c.MkDir())
	c.Assert(fs.MkdirAll("/etc", 0755), check.IsNil)
	c.Assert(fs.WriteFile("/etc/fstab", []byte("/home/workshop /opt/repro-mount none bind,x-systemd.requires=/project 0 0\n"), 0644), check.IsNil)
	lfs := &lazyFs{conn: conn, pid: "42424242", w: "test", fs: fs}
	prev := map[string]workshop.Mount{"data": {Name: "data", Type: workshop.WorkshopWorkshop, What: "/home/workshop", Where: "/opt/repro-mount"}}

	c.Assert(removeMounts(conn, lfs, "42424242", "test", prev), check.IsNil)
	got, err := fs.ReadFile("/etc/fstab")
	c.Assert(err, check.IsNil)
	c.Check(string(got), check.Equals, "")
	c.Check(conn.commands, check.DeepEquals, [][]string{
		{"umount", "/opt/repro-mount"}, {"systemctl", "daemon-reload"}, {"systemctl", "restart", "local-fs.target"},
	})
}

func (mountBackendSuite) TestRemoveMountsStatusError(c *check.C) {
	lookupErr := errors.New("unavailable instance state")
	conn := &mountCommandServer{statusErr: lookupErr}
	fs := fsutil.NewBasePathFs(c.MkDir())
	c.Assert(fs.MkdirAll("/etc", 0755), check.IsNil)
	const fstab = "/home/workshop /opt/repro-mount none bind,x-systemd.requires=/project 0 0\n"
	c.Assert(fs.WriteFile("/etc/fstab", []byte(fstab), 0644), check.IsNil)
	lfs := &lazyFs{conn: conn, pid: "42424242", w: "test", fs: fs}
	prev := map[string]workshop.Mount{"data": {Name: "data", Type: workshop.WorkshopWorkshop, What: "/home/workshop", Where: "/opt/repro-mount"}}
	c.Check(removeMounts(conn, lfs, "42424242", "test", prev), check.Equals, lookupErr)
	got, err := fs.ReadFile("/etc/fstab")
	c.Assert(err, check.IsNil)
	c.Check(string(got), check.Equals, fstab)
	c.Check(conn.commands, check.HasLen, 0)
}

func (mountBackendSuite) TestRemoveMountsStopped(c *check.C) {
	conn := &mountCommandServer{status: api.Stopped, err: errors.New("Instance is not running")}
	fs := fsutil.NewBasePathFs(c.MkDir())
	c.Assert(fs.MkdirAll("/etc", 0755), check.IsNil)
	c.Assert(fs.WriteFile("/etc/fstab", []byte("/home/workshop /opt/repro-mount none bind,x-systemd.requires=/project 0 0\n"), 0644), check.IsNil)
	lfs := &lazyFs{conn: conn, pid: "42424242", w: "test", fs: fs}
	prev := map[string]workshop.Mount{"data": {Name: "data", Type: workshop.WorkshopWorkshop, What: "/home/workshop", Where: "/opt/repro-mount"}}

	c.Assert(removeMounts(conn, lfs, "42424242", "test", prev), check.IsNil)
	got, err := fs.ReadFile("/etc/fstab")
	c.Assert(err, check.IsNil)
	c.Check(string(got), check.Equals, "")
	c.Check(conn.commands, check.HasLen, 0)
}

func (mountBackendSuite) TestSetupMountsStopped(c *check.C) {
	conn := &mountCommandServer{status: api.Stopped, err: errors.New("Instance is not running")}
	fs := fsutil.NewBasePathFs(c.MkDir())
	c.Assert(fs.MkdirAll("/etc", 0755), check.IsNil)
	const fstab = "/home/workshop /opt/repro-mount none bind,x-systemd.requires=/project 0 0\n"
	c.Assert(fs.WriteFile("/etc/fstab", []byte(fstab), 0644), check.IsNil)
	lfs := &lazyFs{conn: conn, pid: "42424242", w: "test", fs: fs}
	prev := map[string]workshop.Mount{"data": {Name: "data", Type: workshop.WorkshopWorkshop, What: "/home/workshop", Where: "/opt/repro-mount"}}

	rev, err := setupMounts(conn, lfs, nil, "42424242", "test", prev, nil)
	c.Assert(err, check.IsNil)
	got, err := fs.ReadFile("/etc/fstab")
	c.Assert(err, check.IsNil)
	c.Check(string(got), check.Equals, "")
	c.Check(conn.commands, check.HasLen, 0)
	rev.Fail()
	got, err = fs.ReadFile("/etc/fstab")
	c.Assert(err, check.IsNil)
	c.Check(string(got), check.Equals, fstab)
	c.Check(conn.commands, check.HasLen, 0)
}
