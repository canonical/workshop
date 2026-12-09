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
	"os"
	"path/filepath"

	"gopkg.in/check.v1"
	"gopkg.in/yaml.v3"

	"github.com/canonical/workshop/internal/osutil/sys"
	"github.com/canonical/workshop/internal/testutil"
	"github.com/canonical/workshop/internal/workshop"
)

type profileSuite struct{}

var _ = check.Suite(&profileSuite{})

func parseFile(c *check.C, text string) *workshop.File {
	var f workshop.File
	c.Assert(yaml.Unmarshal([]byte(text), &f), check.IsNil)
	return &f
}

func (s *profileSuite) TestMerge(c *check.C) {
	tests := []struct {
		summary  string
		def      string
		profiles []string
		expected string
		err      string
	}{{
		summary: "sdk order: system, profiles in order, workshop; deduped",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: go
  - name: node
  - name: system
`,
		profiles: []string{`name: p1
sdks:
  - name: opencode
  - name: node
`, `name: p2
sdks:
  - name: rust
  - name: opencode
`},
		expected: `name: dev
base: ubuntu@24.04
sdks:
  - name: system
  - name: opencode
  - name: node
  - name: rust
  - name: go
profiles:
  - p1
  - p2
`,
	}, {
		summary: "scalars: unset takes the set one, equal is fine",
		def: `name: dev
base: ubuntu@24.04
cpus: 2
`,
		profiles: []string{`name: p1
base: ubuntu@24.04
memory: 4GiB
`, `name: p2
disk: 20GiB
runtime: lxd-vm
`},
		expected: `name: dev
base: ubuntu@24.04
runtime: lxd-vm
cpus: 2
memory: 4GiB
disk: 20GiB
profiles:
  - p1
  - p2
`,
	}, {
		summary:  "base conflict",
		def:      "name: dev\nbase: ubuntu@24.04\n",
		profiles: []string{"name: go\nbase: ubuntu@22.04\n"},
		err:      `cannot merge profiles into the workshop definition: conflict on "base": "ubuntu@24.04" \(workshop\) vs "ubuntu@22.04" \(profile go\)`,
	}, {
		summary:  "explicit container runtime conflicts with a VM profile",
		def:      "name: dev\nbase: ubuntu@24.04\nruntime: lxd-container\n",
		profiles: []string{"name: vm\nruntime: lxd-vm\n"},
		err:      `.*conflict on "runtime": "lxd-container" \(workshop\) vs "lxd-vm" \(profile vm\)`,
	}, {
		summary:  "cpus conflict",
		def:      "name: dev\nbase: ubuntu@24.04\ncpus: 2\n",
		profiles: []string{"name: big\ncpus: 4\n"},
		err:      `.*conflict on "cpus": 2 \(workshop\) vs 4 \(profile big\)`,
	}, {
		summary: "sdk channel conflict",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: node
    channel: 22/stable
`,
		profiles: []string{"name: p\nsdks:\n  - name: node\n    channel: 24/stable\n"},
		err:      `.*conflict on "sdks.node.channel": "22/stable" \(workshop\) vs "24/stable" \(profile p\)`,
	}, {
		summary: "sdk channel: unset takes the set one",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: node
`,
		profiles: []string{"name: p\nsdks:\n  - name: node\n    channel: 24/stable\n"},
		expected: `name: dev
base: ubuntu@24.04
sdks:
  - name: node
    channel: 24/stable
profiles:
  - p
`,
	}, {
		summary: "try SDK conflicts with store SDK",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: node
`,
		profiles: []string{"name: p\nsdks:\n  - name: try-node\n"},
		err:      `.*conflict on "sdks.node": "store" \(workshop\) vs "try" \(profile p\)`,
	}, {
		summary: "plugs and slots: union, identical deduped",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: system
    slots:
      secret:
        interface: secret
  - name: node
    plugs:
      a:
        interface: mount
`,
		profiles: []string{`name: p
sdks:
  - name: system
    slots:
      secret:
        interface: secret
      other:
        interface: secret
  - name: node
    plugs:
      a:
        interface: mount
      b:
        interface: mount
`},
		expected: `name: dev
base: ubuntu@24.04
sdks:
  - name: system
    slots:
      other:
        interface: secret
      secret:
        interface: secret
  - name: node
    plugs:
      a:
        interface: mount
      b:
        interface: mount
profiles:
  - p
`,
	}, {
		summary: "slot conflict",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: system
    slots:
      secret:
        interface: secret
        key: a
`,
		profiles: []string{"name: p\nsdks:\n  - name: system\n    slots:\n      secret:\n        interface: secret\n        key: b\n"},
		err:      `.*conflict on "sdks.system.slots.secret": different slot \(workshop\) vs different slot \(profile p\)`,
	}, {
		summary: "plug bind versus inline conflict",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: a
    slots:
      s:
        interface: mount
  - name: b
    plugs:
      p:
        bind: a:s
`,
		profiles: []string{"name: p\nsdks:\n  - name: b\n    plugs:\n      p:\n        interface: mount\n"},
		err:      `.*conflict on "sdks.b.plugs.p": different plug \(workshop\) vs different plug \(profile p\)`,
	}, {
		summary: "connections: union with normalisation",
		def: `name: dev
base: ubuntu@24.04
sdks:
  - name: a
connections:
  - plug: a:p
    slot: system:s
`,
		profiles: []string{`name: p
sdks:
  - name: a
connections:
  - plug: a:p
    slot: ":s"
  - plug: a:q
    slot: ":s"
`},
		expected: `name: dev
base: ubuntu@24.04
sdks:
  - name: a
connections:
  - plug: a:p
    slot: system:s
  - plug: a:q
    slot: system:s
profiles:
  - p
`,
	}, {
		summary: "actions: union, identical deduped, different conflicts",
		def: `name: dev
base: ubuntu@24.04
actions:
  build: make
`,
		profiles: []string{"name: p\nactions:\n  build: make\n  test: make test\n"},
		expected: `name: dev
base: ubuntu@24.04
actions:
  build: make
  test: make test
profiles:
  - p
`,
	}, {
		summary:  "action conflict",
		def:      "name: dev\nbase: ubuntu@24.04\nactions:\n  build: make\n",
		profiles: []string{"name: p\nactions:\n  build: ninja\n"},
		err:      `.*conflict on "actions.build".*`,
	}, {
		summary:  "profile name never merged",
		def:      "name: dev\nbase: ubuntu@24.04\n",
		profiles: []string{"name: other\n"},
		expected: "name: dev\nbase: ubuntu@24.04\nprofiles:\n  - other\n",
	}}

	for _, t := range tests {
		c.Logf("%s", t.summary)
		def := parseFile(c, t.def)
		var profiles []*workshop.Profile
		for _, text := range t.profiles {
			f := parseFile(c, text)
			profiles = append(profiles, &workshop.Profile{Name: f.Name, File: f})
		}

		merged, err := workshop.Merge(def, profiles)
		if t.err != "" {
			c.Check(err, check.ErrorMatches, t.err)
			continue
		}
		c.Assert(err, check.IsNil)
		out, err := workshop.MarshalFile(merged)
		c.Assert(err, check.IsNil)
		c.Check(string(out), check.Equals, t.expected)
	}
}

func (s *profileSuite) TestMergeRejectsConnectionToBoundPlug(c *check.C) {
	def := parseFile(c, `name: dev
base: ubuntu@24.04
sdks:
  - name: a
    slots:
      s:
        interface: mount
  - name: b
    plugs:
      p:
        bind: a:s
`)
	p := parseFile(c, `name: p
sdks:
  - name: b
connections:
  - plug: b:p
    slot: ":x"
`)
	_, err := workshop.Merge(def, []*workshop.Profile{{Name: "p", File: p}})
	c.Assert(err, check.ErrorMatches, `.*plug is bound`)
}

func (s *profileSuite) TestValidateProfile(c *check.C) {
	tests := []struct {
		summary string
		text    string
		err     string
	}{{
		summary: "minimal",
		text:    "name: p\n",
	}, {
		summary: "try and system allowed",
		text:    "name: p\nsdks:\n  - name: try-foo\n  - name: system\n",
	}, {
		summary: "project SDK",
		text:    "name: p\nsdks:\n  - name: project-foo\n",
		err:     `"foo" SDK: profiles must not declare project SDKs`,
	}, {
		summary: "sketch SDK",
		text:    "name: p\nsdks:\n  - name: sketch\n",
		err:     `"sketch" SDK: profiles must not declare the sketch SDK`,
	}, {
		summary: "invalid name",
		text:    "name: P_1\n",
		err:     `invalid profile name "P_1".*`,
	}, {
		summary: "bad base",
		text:    "name: p\nbase: nope\n",
		err:     `base "nope" not supported`,
	}, {
		summary: "profiles field",
		text:    "name: p\nprofiles: [x]\n",
		err:     `"profiles" is managed by Workshop and must not be set in a definition`,
	}, {
		summary: "connection must be self-contained",
		text:    "name: p\nconnections:\n  - plug: other:x\n    slot: \":y\"\n",
		err:     `cannot connect plug "other:x" to slot "system:y".*`,
	}}
	for _, t := range tests {
		c.Logf("%s", t.summary)
		err := workshop.ValidateProfile(parseFile(c, t.text))
		if t.err == "" {
			c.Check(err, check.IsNil)
		} else {
			c.Check(err, check.ErrorMatches, t.err)
		}
	}
}

func (s *profileSuite) TestEffectiveProfiles(c *check.C) {
	c.Check(workshop.EffectiveProfiles(nil, false), check.HasLen, 0)
	c.Check(workshop.EffectiveProfiles([]string{"a", "default", "b", "a"}, true), check.DeepEquals, []string{"default", "a", "b"})
	c.Check(workshop.EffectiveProfiles([]string{"a", "default"}, false), check.DeepEquals, []string{"a"})
}

func (s *profileSuite) TestNewProfileFile(c *check.C) {
	file, err := workshop.NewProfileFile("my-toolkit", []string{"opencode", "node/24", "try-foo", "bar/latest/edge", "baz/edge"})
	c.Assert(err, check.IsNil)
	out, err := workshop.MarshalFile(file)
	c.Assert(err, check.IsNil)
	c.Check(string(out), check.Equals, `name: my-toolkit
sdks:
  - name: opencode
  - name: node
    channel: 24/stable
  - name: try-foo
  - name: bar
    channel: latest/edge
  - name: baz
    channel: edge
`)

	_, err = workshop.NewProfileFile("my-toolkit", []string{"project-foo"})
	c.Check(err, check.ErrorMatches, `.*must not declare project SDKs`)
	_, err = workshop.NewProfileFile("my-toolkit", []string{"a", "a"})
	c.Check(err, check.ErrorMatches, `"a" SDK must only be included once`)
}

func (s *profileSuite) newStore(c *check.C) *workshop.ProfileStore {
	return &workshop.ProfileStore{
		Dir: filepath.Join(c.MkDir(), "profiles"),
		Uid: sys.Getuid(),
		Gid: sys.Getgid(),
	}
}

func (s *profileSuite) TestStoreLifecycle(c *check.C) {
	store := s.newStore(c)

	names, err := store.List()
	c.Assert(err, check.IsNil)
	c.Check(names, check.HasLen, 0)

	file, err := workshop.NewProfileFile("my-toolkit", []string{"node/24"})
	c.Assert(err, check.IsNil)
	path, err := store.Create(file, false)
	c.Assert(err, check.IsNil)
	c.Check(path, check.Equals, filepath.Join(store.Dir, "my-toolkit.yaml"))

	_, err = store.Create(file, false)
	c.Check(err, check.ErrorMatches, `cannot create profile "my-toolkit": profile already exists`)
	_, err = store.Create(file, true)
	c.Check(err, check.IsNil)

	names, err = store.List()
	c.Assert(err, check.IsNil)
	c.Check(names, check.DeepEquals, []string{"my-toolkit"})

	exists, err := store.Exists("my-toolkit")
	c.Assert(err, check.IsNil)
	c.Check(exists, check.Equals, true)

	profile, err := store.Read("my-toolkit")
	c.Assert(err, check.IsNil)
	c.Check(profile.File.Sdks[0].Channel, check.Equals, "24/stable")

	c.Assert(store.Remove("my-toolkit"), check.IsNil)
	c.Check(store.Remove("my-toolkit"), check.ErrorMatches, `.*profile not found`)
	_, err = store.Read("my-toolkit")
	c.Check(err, check.ErrorMatches, `.*profile not found`)
}

func (s *profileSuite) TestStoreRejectsUnsafeFiles(c *check.C) {
	store := s.newStore(c)
	c.Assert(os.MkdirAll(store.Dir, 0o755), check.IsNil)

	_, err := store.Read("../evil")
	c.Check(err, check.ErrorMatches, `invalid profile name.*`)

	target := filepath.Join(c.MkDir(), "target.yaml")
	c.Assert(os.WriteFile(target, []byte("name: link\n"), 0o644), check.IsNil)
	c.Assert(os.Symlink(target, store.Path("link")), check.IsNil)
	_, err = store.Read("link")
	c.Check(err, check.NotNil)
	c.Check(store.Remove("link"), check.ErrorMatches, `.*not a regular file`)

	c.Assert(os.WriteFile(store.Path("foreign"), []byte("name: foreign\n"), 0o644), check.IsNil)
	store.Uid++
	_, err = store.Read("foreign")
	c.Check(err, check.ErrorMatches, `cannot read profile "foreign": .*not owned by user \d+`)
	store.Uid--

	c.Assert(os.WriteFile(store.Path("mismatch"), []byte("name: other\n"), 0o644), check.IsNil)
	_, err = store.Read("mismatch")
	c.Check(err, check.ErrorMatches, `invalid profile "mismatch": file must be named "other.yaml".*`)

	c.Assert(os.WriteFile(store.Path("bad"), []byte("name: bad\nsdks:\n  - name: project-x\n"), 0o644), check.IsNil)
	_, err = store.Read("bad")
	c.Check(err, check.ErrorMatches, `invalid profile "bad": .*project SDKs`)

	c.Assert(os.WriteFile(store.Path("withprofiles"), []byte("name: withprofiles\nprofiles: [a]\n"), 0o644), check.IsNil)
	_, err = store.Read("withprofiles")
	c.Check(err, check.ErrorMatches, `invalid profile "withprofiles": .*managed by Workshop.*`)
}

func (s *profileSuite) TestProjectReadWorkshop(c *check.C) {
	store := s.newStore(c)
	project := workshop.Project{Path: c.MkDir(), ProjectId: "b8639dea"}
	path := workshop.Filepath(project.Path, "dev")
	c.Assert(os.MkdirAll(filepath.Dir(path), 0o755), check.IsNil)
	c.Assert(os.WriteFile(path, []byte("name: dev\nbase: ubuntu@24.04\nsdks:\n  - name: go\n"), 0o644), check.IsNil)

	// No profiles at all.
	file, err := project.ReadWorkshop(store, "dev", nil)
	c.Assert(err, check.IsNil)
	c.Check(file.Profiles, check.HasLen, 0)

	// A missing explicit profile is an error.
	_, err = project.ReadWorkshop(store, "dev", []string{"nope"})
	c.Check(err, check.ErrorMatches, `.*profile not found`)

	// The default profile is applied first, whether or not it is listed.
	for _, name := range []string{"default", "extra"} {
		file, err := workshop.NewProfileFile(name, []string{"opencode"})
		c.Assert(err, check.IsNil)
		if name == "extra" {
			file.Sdks = []workshop.SdkRecord{{Name: "node"}}
		}
		_, err = store.Create(file, false)
		c.Assert(err, check.IsNil)
	}
	file, err = project.ReadWorkshop(store, "dev", []string{"extra"})
	c.Assert(err, check.IsNil)
	c.Check(file.Profiles, check.DeepEquals, []string{"default", "extra"})
	var names []string
	for _, s := range file.Sdks {
		names = append(names, s.Name)
	}
	c.Check(names, check.DeepEquals, []string{"opencode", "node", "go"})

	// Definitions on disk can't set the profiles field.
	c.Assert(os.WriteFile(path, []byte("name: dev\nbase: ubuntu@24.04\nprofiles: [x]\n"), 0o644), check.IsNil)
	_, err = project.ReadWorkshop(store, "dev", nil)
	c.Check(err, check.ErrorMatches, `.*"profiles" is managed by Workshop.*`)
}

func (s *profileSuite) TestStoreRejectsSymlinkedDirectory(c *check.C) {
	store := s.newStore(c)
	outside := c.MkDir()
	c.Assert(os.WriteFile(filepath.Join(outside, "victim.yaml"), []byte("name: victim\n"), 0o644), check.IsNil)
	c.Assert(os.MkdirAll(filepath.Dir(store.Dir), 0o755), check.IsNil)
	c.Assert(os.Symlink(outside, store.Dir), check.IsNil)

	file, err := workshop.NewProfileFile("my-toolkit", nil)
	c.Assert(err, check.IsNil)
	_, err = store.Create(file, true)
	c.Check(err, check.NotNil)
	c.Check(store.Remove("victim"), check.NotNil)
	_, err = store.Read("victim")
	c.Check(err, check.NotNil)
	_, err = store.List()
	c.Check(err, check.NotNil)

	c.Check(filepath.Join(outside, "victim.yaml"), testutil.FilePresent)
	c.Check(filepath.Join(outside, "my-toolkit.yaml"), testutil.FileAbsent)
}

func (s *profileSuite) TestStoreCreateDoesNotFollowPlantedLinks(c *check.C) {
	store := s.newStore(c)
	outside := filepath.Join(c.MkDir(), "outside")
	c.Assert(os.WriteFile(outside, []byte("secret"), 0o600), check.IsNil)
	c.Assert(os.MkdirAll(filepath.Dir(store.Dir), 0o755), check.IsNil)
	c.Assert(os.Symlink(outside, store.Dir+".mkdir-new"), check.IsNil)

	file, err := workshop.NewProfileFile("my-toolkit", nil)
	c.Assert(err, check.IsNil)
	_, err = store.Create(file, false)
	c.Assert(err, check.IsNil)

	info, err := os.Stat(outside)
	c.Assert(err, check.IsNil)
	c.Check(info.Mode().Perm(), check.Equals, os.FileMode(0o600))
	c.Check(filepath.Join(store.Dir, "my-toolkit.yaml"), testutil.FilePresent)
}

func (s *profileSuite) TestReadWorkshopBaseFromProfile(c *check.C) {
	store := s.newStore(c)
	file, err := workshop.NewProfileFile("base-only", nil)
	c.Assert(err, check.IsNil)
	file.Base = "ubuntu@24.04"
	_, err = store.Create(file, false)
	c.Assert(err, check.IsNil)

	dir := c.MkDir()
	c.Assert(os.MkdirAll(filepath.Join(dir, ".workshop"), 0o755), check.IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, ".workshop", "dev.yaml"), []byte("name: dev\n"), 0o644), check.IsNil)
	project := &workshop.Project{Path: dir, ProjectId: "b8639dea"}

	_, err = project.ReadWorkshop(store, "dev", nil)
	c.Check(err, check.ErrorMatches, `base "" not supported`)

	merged, err := project.ReadWorkshop(store, "dev", []string{"base-only"})
	c.Assert(err, check.IsNil)
	c.Check(merged.Base, check.Equals, "ubuntu@24.04")
}
