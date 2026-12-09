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

package workshop_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"gopkg.in/check.v1"

	"github.com/canonical/workshop/internal/osutil/sys"
	"github.com/canonical/workshop/internal/sdk"
	"github.com/canonical/workshop/internal/workshop"
)

type profileSuite struct {
	project workshop.Project
	dir     string
	uid     sys.UserID
}

var _ = check.Suite(&profileSuite{})

func (s *profileSuite) SetUpTest(c *check.C) {
	s.project = workshop.Project{Path: c.MkDir(), ProjectId: "b8639dea"}
	s.dir = workshop.ProfilesDir(c.MkDir())
	s.uid = sys.UserID(os.Getuid())
	c.Assert(os.MkdirAll(s.dir, 0755), check.IsNil)
}

func (s *profileSuite) writeDefinition(c *check.C, content string) {
	path := workshop.Filepath(s.project.Path, "dev")
	c.Assert(os.MkdirAll(filepath.Dir(path), 0755), check.IsNil)
	c.Assert(os.WriteFile(path, []byte(content), 0644), check.IsNil)
}

func (s *profileSuite) writeProfile(c *check.C, name, content string) {
	c.Assert(os.WriteFile(filepath.Join(s.dir, name+".yaml"), []byte(content), 0644), check.IsNil)
}

func (s *profileSuite) compose(selected ...string) (*workshop.File, error) {
	profiles, err := workshop.ReadProfiles(s.dir, s.uid, selected)
	if err != nil {
		return nil, err
	}
	return s.project.ComposedWorkshop("dev", profiles)
}

func (s *profileSuite) TestComposeOrder(c *check.C) {
	s.writeDefinition(c, `
name: dev
base: ubuntu@24.04
sdks:
  - name: go
  - name: node
    channel: 24/stable
connections:
  - plug: go:ssh-agent
    slot: system:ssh-agent
actions:
  build: go build
`)
	s.writeProfile(c, "default", `
sdks:
  - name: opencode
connections:
  - plug: opencode:ssh-agent
    slot: :ssh-agent
`)
	s.writeProfile(c, "my-toolkit", `
name: my-toolkit
sdks:
  - name: node
    channel: "24"
  - name: system
    slots:
      openai-secret:
        interface: secret
connections:
  - plug: opencode:ssh-agent
    slot: system:ssh-agent
actions:
  lint: npm run lint
`)
	s.writeProfile(c, "go", `
sdks:
  - name: try-gopls
  - name: go
actions:
  build: |
    go build
`)

	file, err := s.compose("my-toolkit", "go", "default", "go")
	c.Assert(err, check.IsNil)

	c.Check(file.Name, check.Equals, "dev")
	c.Check(file.Profiles, check.DeepEquals, []string{"default", "my-toolkit", "go"})
	c.Check(file.Base, check.Equals, "ubuntu@24.04")

	var names []string
	for _, s := range file.Sdks {
		names = append(names, s.Name)
	}
	c.Check(names, check.DeepEquals, []string{"opencode", "node", "system", "gopls", "go"})
	c.Check(file.Sdks[1].Channel, check.Equals, "24")
	c.Check(file.Sdks[3].Source, check.Equals, sdk.TrySource)
	c.Check(file.Sdks[2].Slots, check.DeepEquals, map[string]any{
		"openai-secret": map[string]any{"interface": "secret"},
	})

	c.Check(file.Connections, check.DeepEquals, []workshop.Connection{{
		PlugRef: workshop.PlugRef{Sdk: "opencode", Name: "ssh-agent"},
		SlotRef: workshop.SlotRef{Sdk: "system", Name: "ssh-agent"},
	}, {
		PlugRef: workshop.PlugRef{Sdk: "go", Name: "ssh-agent"},
		SlotRef: workshop.SlotRef{Sdk: "system", Name: "ssh-agent"},
	}})

	c.Check(file.Actions, check.HasLen, 2)
	c.Check(file.Actions["build"].String(), check.Equals, "go build")
	c.Check(file.Actions["lint"].String(), check.Equals, "npm run lint")
}

func (s *profileSuite) TestComposeNoProfiles(c *check.C) {
	s.writeDefinition(c, `
name: dev
base: ubuntu@24.04
sdks:
  - name: go
    plugs:
      cache:
        interface: mount
`)

	file, err := s.compose()
	c.Assert(err, check.IsNil)

	expected, err := s.project.Workshop("dev")
	c.Assert(err, check.IsNil)
	c.Check(file, check.DeepEquals, expected)
	c.Check(file.Profiles, check.IsNil)
}

func (s *profileSuite) TestComposeFields(c *check.C) {
	tests := []struct {
		definition string
		profile    string
		check      func(*workshop.File)
		err        string
	}{{
		definition: "",
		profile:    "runtime: lxd-vm\ncpus: 4\nmemory: 8GiB\ndisk: 20GiB",
		check: func(f *workshop.File) {
			c.Check(f.Runtime, check.Equals, workshop.RuntimeLXDVM)
			c.Check(f.CPUs, check.Equals, 4)
			c.Check(f.Memory, check.Equals, "8GiB")
			c.Check(f.Disk, check.Equals, "20GiB")
		},
	}, {
		definition: "runtime: lxd-vm\ncpus: 4\nmemory: 8GiB\ndisk: 20GiB",
		profile:    "",
		check: func(f *workshop.File) {
			c.Check(f.Runtime, check.Equals, workshop.RuntimeLXDVM)
			c.Check(f.CPUs, check.Equals, 4)
		},
	}, {
		definition: "runtime: lxd-vm\ncpus: 4",
		profile:    "base: ubuntu@24.04\nruntime: lxd-vm\ncpus: 4",
		check: func(f *workshop.File) {
			c.Check(f.Runtime, check.Equals, workshop.RuntimeLXDVM)
			c.Check(f.CPUs, check.Equals, 4)
		},
	}, {
		definition: "runtime: lxd-container",
		profile:    "runtime: lxd-vm",
		err:        `cannot apply profiles: profile "p" sets "runtime" to "lxd-vm", but workshop "dev" sets it to "lxd-container"`,
	}, {
		definition: "",
		profile:    "base: ubuntu@22.04",
		err:        `cannot apply profiles: profile "p" sets "base" to "ubuntu@22.04", but workshop "dev" sets it to "ubuntu@24.04"`,
	}, {
		definition: "cpus: 0",
		profile:    "cpus: 2",
		err:        `cannot apply profiles: profile "p" sets "cpus" to "2", but workshop "dev" sets it to "0"`,
	}, {
		definition: "memory: 8GiB",
		profile:    "memory: 4GiB",
		err:        `cannot apply profiles: profile "p" sets "memory" to "4GiB", but workshop "dev" sets it to "8GiB"`,
	}, {
		definition: "disk: 8GiB",
		profile:    "disk: 4GiB",
		err:        `cannot apply profiles: profile "p" sets "disk" to "4GiB", but workshop "dev" sets it to "8GiB"`,
	}}

	for i, test := range tests {
		comment := check.Commentf("test %d", i)
		s.writeDefinition(c, "name: dev\nbase: ubuntu@24.04\n"+test.definition)
		s.writeProfile(c, "p", test.profile)

		file, err := s.compose("p")
		if test.err != "" {
			c.Check(err, check.ErrorMatches, test.err, comment)
			continue
		}
		c.Assert(err, check.IsNil, comment)
		test.check(file)
	}
}

func (s *profileSuite) TestComposeSdkConflicts(c *check.C) {
	tests := []struct {
		definition string
		profile    string
		err        string
	}{{
		definition: "- name: node",
		profile:    "- name: node\n  channel: latest/stable",
	}, {
		definition: "- name: node\n  channel: 24/stable",
		profile:    "- name: node\n  channel: \"24\"",
	}, {
		definition: "- name: node\n  channel: 24/stable",
		profile:    "- name: node\n  channel: 22/stable",
		err:        `cannot apply profiles: profile "p" requires SDK "node/22/stable", but workshop "dev" requires "node/24/stable"`,
	}, {
		definition: "- name: node",
		profile:    "- name: try-node",
		err:        `cannot apply profiles: profile "p" requires SDK "try-node", but workshop "dev" requires "node/latest/stable"`,
	}, {
		definition: "- name: go\n  plugs:\n    cache:\n      interface: mount\n      host-source: $HOME/.cache",
		profile:    "- name: go\n  plugs:\n    cache:\n      host-source: $HOME/.cache\n      interface: mount",
	}, {
		definition: "- name: go\n  plugs:\n    cache:\n      interface: mount\n      host-source: $HOME/.cache",
		profile:    "- name: go\n  plugs:\n    cache:\n      interface: mount\n      host-source: $HOME/.go",
		err:        `cannot apply profiles: profile "p" and workshop "dev" define plug "go:cache" differently`,
	}, {
		definition: "- name: go\n  plugs:\n    ssh-agent:",
		profile:    "- name: go\n  plugs:\n    ssh-agent:\n      interface: ssh-agent",
	}, {
		definition: "- name: go\n  plugs:\n    agent: ssh-agent",
		profile:    "- name: go\n  plugs:\n    agent:\n      interface: ssh-agent",
	}, {
		definition: "- name: system\n  slots:\n    key: secret",
		profile:    "- name: system\n  slots:\n    key:\n      interface: secret",
	}, {
		definition: "- name: go\n  plugs:\n    ssh:\n      bind: node:ssh\n- name: node",
		profile:    "- name: go\n  plugs:\n    ssh:\n      interface: ssh-agent",
		err:        `cannot apply profiles: profile "p" and workshop "dev" define plug "go:ssh" differently`,
	}, {
		definition: "- name: go\n  plugs:\n    ssh:\n      bind: node:ssh\n- name: node\n- name: rust",
		profile:    "- name: go\n  plugs:\n    ssh:\n      bind: rust:ssh",
		err:        `cannot apply profiles: profile "p" and workshop "dev" define plug "go:ssh" differently`,
	}, {
		definition: "- name: system\n  slots:\n    key:\n      interface: secret\n      provider: a",
		profile:    "- name: system\n  slots:\n    key:\n      interface: secret\n      provider: b",
		err:        `cannot apply profiles: profile "p" and workshop "dev" define slot "system:key" differently`,
	}}

	for i, test := range tests {
		comment := check.Commentf("test %d", i)
		s.writeDefinition(c, "name: dev\nbase: ubuntu@24.04\nsdks:\n"+test.definition)
		s.writeProfile(c, "p", "sdks:\n"+test.profile)

		_, err := s.compose("p")
		if test.err == "" {
			c.Check(err, check.IsNil, comment)
		} else {
			c.Check(err, check.ErrorMatches, test.err, comment)
		}
	}
}

func (s *profileSuite) TestComposeActionConflict(c *check.C) {
	s.writeDefinition(c, "name: dev\nbase: ubuntu@24.04\nactions:\n  build: go build\n")
	s.writeProfile(c, "a", "actions:\n  build: make\n")

	_, err := s.compose("a")
	c.Check(err, check.ErrorMatches, `cannot apply profiles: profile "a" and workshop "dev" define action "build" differently`)
}

func (s *profileSuite) TestComposeValidatesResult(c *check.C) {
	s.writeDefinition(c, "name: dev\nbase: ubuntu@24.04\nsdks:\n  - name: go\n")
	s.writeProfile(c, "uses-go", "connections:\n  - plug: go:ssh-agent\n    slot: :ssh-agent\n")
	s.writeProfile(c, "uses-node", "connections:\n  - plug: node:ssh-agent\n    slot: :ssh-agent\n")

	file, err := s.compose("uses-go")
	c.Assert(err, check.IsNil)
	c.Check(file.Connections, check.HasLen, 1)

	_, err = s.compose("uses-node")
	c.Check(err, check.ErrorMatches, `cannot apply profiles: cannot connect plug "node:ssh-agent" to slot "system:ssh-agent": workshop "dev" has no SDK named "node"`)
}

func (s *profileSuite) TestInvalidProfiles(c *check.C) {
	tests := []struct {
		profile string
		err     string
	}{
		{"sdks:\n  - name: project-linter", `invalid profile ".*": profile cannot include "project-linter" SDK`},
		{"sdks:\n  - name: sketch", `invalid profile ".*": profile cannot include "sketch" SDK`},
		{"sdks:\n  - name: go\n  - name: go", `invalid profile ".*": "go" SDK must only be included once`},
		{"name: other", `invalid profile ".*": profile "p" must not be named "other" in its "name" field`},
		{"profiles: [a]", `invalid profile ".*": "profiles" cannot be set in a profile`},
		{"base: ubuntu@18.04", `invalid profile ".*": base "ubuntu@18.04" not supported`},
		{"memory: 8", `invalid profile ".*": invalid memory size "8".*`},
		{"unknown: 1", `invalid profile ".*": workshop definition YAML contains unknown fields: "unknown".*`},
	}

	for i, test := range tests {
		s.writeProfile(c, "p", test.profile)
		_, err := workshop.ReadProfile(s.dir, s.uid, "p")
		c.Check(err, check.ErrorMatches, test.err, check.Commentf("test %d", i))
	}
}

func (s *profileSuite) TestReadProfilesMissing(c *check.C) {
	profiles, err := workshop.ReadProfiles(filepath.Join(c.MkDir(), "missing"), s.uid, nil)
	c.Assert(err, check.IsNil)
	c.Check(profiles, check.HasLen, 0)

	for _, name := range []string{"go", "default"} {
		_, err = workshop.ReadProfiles(s.dir, s.uid, []string{name})
		notFound, ok := errors.AsType[*workshop.ProfileNotFoundError](err)
		c.Assert(ok, check.Equals, true, check.Commentf("%v", err))
		c.Check(notFound.Name, check.Equals, name)
		c.Check(err, check.ErrorMatches, `profile "`+name+`" not found at ".*/profiles/`+name+`.yaml"`)
	}

	_, err = workshop.ReadProfiles(s.dir, s.uid, []string{"../go"})
	c.Check(err, check.ErrorMatches, `invalid profile name "../go": .*`)
}

func (s *profileSuite) TestReadProfileUnsafe(c *check.C) {
	s.writeProfile(c, "mine", "cpus: 2\n")
	_, err := workshop.ReadProfile(s.dir, s.uid+1, "mine")
	c.Check(err, check.ErrorMatches, `cannot read profile "mine": ".*/mine.yaml" is not owned by the user`)

	outside := filepath.Join(c.MkDir(), "outside.yaml")
	c.Assert(os.WriteFile(outside, []byte("cpus: 2\n"), 0644), check.IsNil)
	c.Assert(os.Symlink(outside, filepath.Join(s.dir, "link.yaml")), check.IsNil)
	_, err = workshop.ReadProfile(s.dir, s.uid, "link")
	c.Check(err, check.ErrorMatches, `cannot read profile "link": ".*/link.yaml" links outside ".*/profiles"`)

	c.Assert(os.Symlink("mine.yaml", filepath.Join(s.dir, "inside.yaml")), check.IsNil)
	_, err = workshop.ReadProfile(s.dir, s.uid, "inside")
	c.Check(err, check.IsNil)

	c.Assert(syscall.Mkfifo(filepath.Join(s.dir, "fifo.yaml"), 0644), check.IsNil)
	_, err = workshop.ReadProfile(s.dir, s.uid, "fifo")
	c.Check(err, check.ErrorMatches, `cannot read profile "fifo": ".*/fifo.yaml" is not a regular file`)

	s.writeProfile(c, "large", "#"+strings.Repeat(" ", workshop.MaxProfileSize))
	_, err = workshop.ReadProfile(s.dir, s.uid, "large")
	c.Check(err, check.ErrorMatches, `cannot read profile "large": ".*/large.yaml" is larger than 1048576 bytes`)
}

func (s *profileSuite) TestDefinitionRejectsProfiles(c *check.C) {
	s.writeDefinition(c, "name: dev\nbase: ubuntu@24.04\nprofiles: [go]\n")
	_, err := s.project.Workshop("dev")
	c.Check(err, check.ErrorMatches, `"profiles" cannot be set in a workshop definition; use "--profile" instead`)
}

func (s *profileSuite) TestSelectProfiles(c *check.C) {
	applied := []string{"default", "my-toolkit", "go"}
	c.Check(workshop.SelectProfiles(applied, nil), check.DeepEquals, []string{"my-toolkit", "go"})
	c.Check(workshop.SelectProfiles(applied, &[]string{}), check.DeepEquals, []string{})
	c.Check(workshop.SelectProfiles(applied, &[]string{"node"}), check.DeepEquals, []string{"node"})
	c.Check(applied, check.DeepEquals, []string{"default", "my-toolkit", "go"})
}
