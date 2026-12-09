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

package workshop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
	"gopkg.in/yaml.v3"

	"github.com/canonical/workshop/internal/osutil"
	"github.com/canonical/workshop/internal/osutil/sys"
	"github.com/canonical/workshop/internal/sdk"
)

// DefaultProfile is the name of the profile that is applied to every workshop
// at launch or refresh, if it exists.
const DefaultProfile = "default"

// maxProfileSize limits the size of profile files the daemon agrees to read.
const maxProfileSize = 1 << 20

var (
	ErrProfileNotFound = errors.New("profile not found")
	ErrProfileExists   = errors.New("profile already exists")
)

// Profile is a named fragment of a workshop definition.
type Profile struct {
	Name string
	File *File
}

// ValidateProfileName checks that the name is acceptable as a profile name.
// Profile names follow the same rules as workshop names, which also makes them
// safe to use as file names.
func ValidateProfileName(name string) error {
	if !workshopName.MatchString(name) {
		return fmt.Errorf("invalid profile name %q: must start with a letter and only include digits, lowercase letters, and hyphens joining them", name)
	}
	if len(name) > MAX_WORKSHOP_NAME_LENGTH {
		return fmt.Errorf("invalid profile name %q: too long", name)
	}
	return nil
}

// ValidateProfile validates a profile on its own. A profile has to be
// self-contained: it is never validated against the definition it is merged
// into.
func ValidateProfile(file *File) error {
	if err := ValidateProfileName(file.Name); err != nil {
		return err
	}
	if len(file.Profiles) > 0 {
		return errProfilesField
	}
	if file.Base != "" && !slices.Contains(SupportedBases, file.Base) {
		return fmt.Errorf("base %q not supported", file.Base)
	}
	for _, s := range file.Sdks {
		switch s.Source {
		case sdk.ProjectSource:
			return fmt.Errorf("%q SDK: profiles must not declare project SDKs", s.Name)
		case sdk.SketchSource:
			return fmt.Errorf("%q SDK: profiles must not declare the sketch SDK", s.Name)
		}
	}
	return validateCommon(file)
}

// EffectiveProfiles returns the profiles to apply for the requested names.
// The default profile always comes first, and only if it exists.
func EffectiveProfiles(names []string, defaultExists bool) []string {
	effective := make([]string, 0, len(names)+1)
	if defaultExists {
		effective = append(effective, DefaultProfile)
	}
	for _, name := range names {
		if name != DefaultProfile && !slices.Contains(effective, name) {
			effective = append(effective, name)
		}
	}
	return effective
}

// NewProfileFile builds a profile from SDK specifications such as "opencode",
// "node/24" or "try-mysdk".
func NewProfileFile(name string, sdks []string) (*File, error) {
	file := &File{Name: name}
	for _, spec := range sdks {
		sdkName, channel, _ := strings.Cut(spec, "/")
		if channel != "" && !strings.Contains(channel, "/") && !sdk.IsRisk(channel) {
			channel += "/stable"
		}
		name, source, err := ParseSdkName(sdkName)
		if err != nil {
			return nil, err
		}
		file.Sdks = append(file.Sdks, SdkRecord{Name: name, Channel: channel, Source: source})
	}
	if err := ValidateProfile(file); err != nil {
		return nil, err
	}
	return file, nil
}

type mergeSource struct {
	label string
	file  *File
}

type merger struct {
	out     File
	origins map[string]string
}

// Merge combines a workshop definition with profiles, which must be listed in
// the order they are applied. Anything that can be merged is merged, and a
// conflict is an error. The workshop name is never merged. The SDKs are ordered
// by profile and then by the definition, with the system SDK first.
func Merge(def *File, profiles []*Profile) (*File, error) {
	sources := []mergeSource{{"workshop", def}}
	for _, p := range profiles {
		sources = append(sources, mergeSource{"profile " + p.Name, p.File})
	}

	m := merger{
		out:     File{Name: def.Name},
		origins: make(map[string]string),
	}
	for _, src := range sources {
		if err := m.merge(src); err != nil {
			return nil, fmt.Errorf("cannot merge profiles into the workshop definition: %w", err)
		}
	}

	m.order(profiles, def)
	for _, p := range profiles {
		m.out.Profiles = append(m.out.Profiles, p.Name)
	}

	if err := ValidateFile(&m.out); err != nil {
		return nil, fmt.Errorf("cannot merge profiles into the workshop definition: %w", err)
	}
	return &m.out, nil
}

func conflict(field, a, srcA, b, srcB string) error {
	return fmt.Errorf("conflict on %q: %s (%s) vs %s (%s)", field, a, srcA, b, srcB)
}

func mergeValue[T comparable](m *merger, field string, dst *T, val T, src string, format func(T) string) error {
	var zero T
	if val == zero {
		return nil
	}
	if *dst == zero {
		*dst = val
		m.origins[field] = src
		return nil
	}
	if *dst != val {
		return conflict(field, format(*dst), m.origins[field], format(val), src)
	}
	return nil
}

func (m *merger) merge(src mergeSource) error {
	f := src.file
	quote := func(s string) string { return fmt.Sprintf("%q", s) }
	integer := func(i int) string { return fmt.Sprint(i) }

	if err := mergeValue(m, "base", &m.out.Base, f.Base, src.label, quote); err != nil {
		return err
	}
	if err := mergeValue(m, "cpus", &m.out.CPUs, f.CPUs, src.label, integer); err != nil {
		return err
	}
	if err := mergeValue(m, "memory", &m.out.Memory, f.Memory, src.label, quote); err != nil {
		return err
	}
	if err := mergeValue(m, "disk", &m.out.Disk, f.Disk, src.label, quote); err != nil {
		return err
	}
	if f.runtimeSet {
		if !m.out.runtimeSet {
			m.out.Runtime = f.Runtime
			m.out.runtimeSet = true
			m.origins["runtime"] = src.label
		} else if m.out.Runtime != f.Runtime {
			a, _ := m.out.Runtime.MarshalText()
			b, _ := f.Runtime.MarshalText()
			return conflict("runtime", fmt.Sprintf("%q", a), m.origins["runtime"], fmt.Sprintf("%q", b), src.label)
		}
	}

	for _, rec := range f.Sdks {
		if err := m.mergeSdk(rec, src.label); err != nil {
			return err
		}
	}

	for _, conn := range f.Connections {
		if !slices.Contains(m.out.Connections, conn) {
			m.out.Connections = append(m.out.Connections, conn)
		}
	}

	for _, name := range slices.Sorted(maps.Keys(f.Actions)) {
		action := f.Actions[name]
		field := fmt.Sprintf("actions.%s", name)
		cur, ok := m.out.Actions[name]
		if !ok {
			if m.out.Actions == nil {
				m.out.Actions = make(map[string]Action)
			}
			m.out.Actions[name] = action
			m.origins[field] = src.label
		} else if cur.String() != action.String() {
			return conflict(field, "different script", m.origins[field], "different script", src.label)
		}
	}
	return nil
}

func (m *merger) mergeSdk(rec SdkRecord, label string) error {
	idx := slices.IndexFunc(m.out.Sdks, func(s SdkRecord) bool { return s.Name == rec.Name })
	if idx < 0 {
		rec.Plugs = maps.Clone(rec.Plugs)
		rec.Slots = maps.Clone(rec.Slots)
		m.out.Sdks = append(m.out.Sdks, rec)
		for name := range rec.Plugs {
			m.origins[fmt.Sprintf("sdks.%s.plugs.%s", rec.Name, name)] = label
		}
		for name := range rec.Slots {
			m.origins[fmt.Sprintf("sdks.%s.slots.%s", rec.Name, name)] = label
		}
		m.origins["sdks."+rec.Name] = label
		if rec.Channel != "" {
			m.origins[fmt.Sprintf("sdks.%s.channel", rec.Name)] = label
		}
		return nil
	}

	cur := &m.out.Sdks[idx]
	origin := m.origins["sdks."+rec.Name]
	if cur.Source != rec.Source {
		return conflict("sdks."+rec.Name, sourceName(cur.Source), origin, sourceName(rec.Source), label)
	}
	if rec.Channel != "" {
		channelField := fmt.Sprintf("sdks.%s.channel", rec.Name)
		quote := func(s string) string { return fmt.Sprintf("%q", s) }
		if err := mergeValue(m, channelField, &cur.Channel, rec.Channel, label, quote); err != nil {
			return err
		}
	}

	for _, name := range slices.Sorted(maps.Keys(rec.Plugs)) {
		field := fmt.Sprintf("sdks.%s.plugs.%s", rec.Name, name)
		plug := rec.Plugs[name]
		existing, ok := cur.Plugs[name]
		if !ok {
			if cur.Plugs == nil {
				cur.Plugs = make(map[string]PlugOrBind)
			}
			cur.Plugs[name] = plug
			m.origins[field] = label
		} else if !reflect.DeepEqual(existing, plug) {
			return conflict(field, "different plug", m.origins[field], "different plug", label)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rec.Slots)) {
		field := fmt.Sprintf("sdks.%s.slots.%s", rec.Name, name)
		slot := rec.Slots[name]
		existing, ok := cur.Slots[name]
		if !ok {
			if cur.Slots == nil {
				cur.Slots = make(map[string]any)
			}
			cur.Slots[name] = slot
			m.origins[field] = label
		} else if !reflect.DeepEqual(existing, slot) {
			return conflict(field, "different slot", m.origins[field], "different slot", label)
		}
	}
	return nil
}

// order sorts the merged SDKs: the system SDK first, then SDKs in order of
// their first appearance in profile 1, ..., N and finally in the definition.
func (m *merger) order(profiles []*Profile, def *File) {
	var names []string
	add := func(f *File) {
		for _, s := range f.Sdks {
			if !slices.Contains(names, s.Name) {
				names = append(names, s.Name)
			}
		}
	}
	for _, p := range profiles {
		add(p.File)
	}
	add(def)

	rank := func(s SdkRecord) int {
		if sdk.IsSystem(s.Name) {
			return -1
		}
		return slices.Index(names, s.Name)
	}
	slices.SortStableFunc(m.out.Sdks, func(a, b SdkRecord) int { return rank(a) - rank(b) })
}

// ProfileStore reads and writes the profiles of a single user.
type ProfileStore struct {
	Dir string
	Uid sys.UserID
	Gid sys.GroupID
}

// NewProfileStore locates the profiles of the given user.
func NewProfileStore(username string) (*ProfileStore, error) {
	usr, env, err := osutil.UserAndEnv(username)
	if err != nil {
		return nil, err
	}
	return ProfileStoreAt(UserDataRootDir(usr.HomeDir, env), usr)
}

// ProfileStoreAt locates the profiles of a user given their data directory.
func ProfileStoreAt(userDataDir string, usr *user.User) (*ProfileStore, error) {
	uid, gid, err := osutil.UidGid(usr)
	if err != nil {
		return nil, err
	}
	return &ProfileStore{Dir: filepath.Join(userDataDir, "profiles"), Uid: uid, Gid: gid}, nil
}

// Path returns the location of the named profile.
func (s *ProfileStore) Path(name string) string {
	return filepath.Join(s.Dir, filename(name))
}

// openDir pins the profiles directory. The daemon runs with more privileges
// than the user, who controls the directory, so all later operations are
// relative to the returned descriptor. The directory must be a real directory
// owned by the user: a symbolic link, which the user could retarget at any
// time, is refused.
func (s *ProfileStore) openDir() (int, error) {
	fd, err := unix.Open(s.Dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		unix.Close(fd)
		return -1, err
	}
	if sys.UserID(st.Uid) != s.Uid {
		unix.Close(fd)
		return -1, fmt.Errorf("%q is not owned by user %d", s.Dir, s.Uid)
	}
	return fd, nil
}

// ensureDir creates the profiles directory and any missing parents. Unlike
// osutil.MkdirAllChown, it never changes the owner of a path that existed
// already: the user can plant a symbolic link where the daemon expects to
// create a directory, and the daemon would follow it as root.
func (s *ProfileStore) ensureDir() error {
	existing := filepath.Clean(s.Dir)
	var missing []string
	for {
		if _, err := os.Stat(existing); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		missing = append(missing, filepath.Base(existing))
		parent := filepath.Dir(existing)
		if parent == existing {
			return fmt.Errorf("cannot find the root of %q", s.Dir)
		}
		existing = parent
	}
	if len(missing) == 0 {
		return nil
	}

	fd, err := unix.Open(existing, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	for _, name := range slices.Backward(missing) {
		// Mkdirat fails on a planted symbolic link instead of following it.
		if err := unix.Mkdirat(fd, name, 0o755); err != nil {
			unix.Close(fd)
			return err
		}
		next, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			return err
		}
		fd = next
		if err := unix.Fchown(fd, int(s.Uid), int(s.Gid)); err != nil {
			unix.Close(fd)
			return err
		}
	}
	return unix.Close(fd)
}

func (s *ProfileStore) checkStat(st *unix.Stat_t) error {
	if st.Mode&unix.S_IFMT != unix.S_IFREG {
		return errors.New("not a regular file")
	}
	if sys.UserID(st.Uid) != s.Uid {
		return fmt.Errorf("file is not owned by user %d", s.Uid)
	}
	return nil
}

// Exists reports whether the named profile exists.
func (s *ProfileStore) Exists(name string) (bool, error) {
	if err := ValidateProfileName(name); err != nil {
		return false, err
	}
	dir, err := s.openDir()
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer unix.Close(dir)

	var st unix.Stat_t
	err = unix.Fstatat(dir, filename(name), &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// Read loads and validates the named profile. The file must be a regular file
// owned by the user and must not be a symbolic link.
func (s *ProfileStore) Read(name string) (*Profile, error) {
	if err := ValidateProfileName(name); err != nil {
		return nil, err
	}

	dir, err := s.openDir()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read profile %q: %w", name, ErrProfileNotFound)
		}
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	defer unix.Close(dir)

	fd, err := unix.Openat(dir, filename(name), unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read profile %q: %w", name, ErrProfileNotFound)
		}
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	f := os.NewFile(uintptr(fd), s.Path(name))
	defer f.Close()

	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	if err := s.checkStat(&st); err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	if st.Size > maxProfileSize {
		return nil, fmt.Errorf("cannot read profile %q: file is too large", name)
	}

	buf, err := io.ReadAll(io.LimitReader(f, maxProfileSize+1))
	if err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}

	var file File
	if err := yaml.Unmarshal(buf, &file); err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	if err := ValidateProfile(&file); err != nil {
		return nil, fmt.Errorf("invalid profile %q: %w", name, err)
	}
	if file.Name != name {
		return nil, fmt.Errorf("invalid profile %q: file must be named %q (now: %q)", name, filename(file.Name), filename(name))
	}
	return &Profile{Name: name, File: &file}, nil
}

// List returns the names of the user's profiles in alphabetical order.
func (s *ProfileStore) List() ([]string, error) {
	dir, err := s.openDir()
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot list profiles: %w", err)
	}
	// os.File takes over the descriptor.
	d := os.NewFile(uintptr(dir), s.Dir)
	defer d.Close()

	entries, err := d.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("cannot list profiles: %w", err)
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })

	var names []string
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".yaml")
		if !ok || !entry.Type().IsRegular() || ValidateProfileName(name) != nil {
			continue
		}
		names = append(names, name)
	}
	return names, nil
}

// Create writes a new profile and returns its path. An existing profile is only
// replaced if force is set.
func (s *ProfileStore) Create(file *File, force bool) (string, error) {
	if err := ValidateProfile(file); err != nil {
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, err)
	}
	buf, err := MarshalFile(file)
	if err != nil {
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, err)
	}

	if err := s.ensureDir(); err != nil {
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, err)
	}
	dir, err := s.openDir()
	if err != nil {
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, err)
	}
	defer unix.Close(dir)

	target := filename(file.Name)
	var st unix.Stat_t
	err = unix.Fstatat(dir, target, &st, unix.AT_SYMLINK_NOFOLLOW)
	switch {
	case err == nil && !force:
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, ErrProfileExists)
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, err)
	}

	if err := s.writeAt(dir, target, buf); err != nil {
		return "", fmt.Errorf("cannot create profile %q: %w", file.Name, err)
	}
	return s.Path(file.Name), nil
}

// writeAt atomically replaces name in the pinned directory.
func (s *ProfileStore) writeAt(dir int, name string, data []byte) (err error) {
	tmp := fmt.Sprintf(".%s.%d.tmp", name, os.Getpid())
	fd, err := unix.Openat(dir, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0o644)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), tmp)
	defer func() {
		f.Close()
		if err != nil {
			unix.Unlinkat(dir, tmp, 0)
		}
	}()

	if err := unix.Fchown(fd, int(s.Uid), int(s.Gid)); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return unix.Renameat(dir, tmp, dir, name)
}

// Remove deletes the named profile.
func (s *ProfileStore) Remove(name string) error {
	if err := ValidateProfileName(name); err != nil {
		return err
	}
	dir, err := s.openDir()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("cannot remove profile %q: %w", name, ErrProfileNotFound)
		}
		return fmt.Errorf("cannot remove profile %q: %w", name, err)
	}
	defer unix.Close(dir)

	var st unix.Stat_t
	err = unix.Fstatat(dir, filename(name), &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot remove profile %q: %w", name, ErrProfileNotFound)
	}
	if err != nil {
		return fmt.Errorf("cannot remove profile %q: %w", name, err)
	}
	if err := s.checkStat(&st); err != nil {
		return fmt.Errorf("cannot remove profile %q: %w", name, err)
	}
	if err := unix.Unlinkat(dir, filename(name), 0); err != nil {
		return fmt.Errorf("cannot remove profile %q: %w", name, err)
	}
	return nil
}

// ReadWorkshop reads the definition of a workshop and merges the given
// profiles into it. A missing default profile is skipped silently, any other
// missing profile is an error.
func (p *Project) ReadWorkshop(store *ProfileStore, name string, requested []string) (*File, error) {
	file, err := p.workshop(name, false)
	if err != nil {
		return nil, err
	}

	defaultExists, err := store.Exists(DefaultProfile)
	if err != nil {
		return nil, err
	}
	names := EffectiveProfiles(requested, defaultExists)
	if len(names) == 0 {
		if err := validateBase(file.Base); err != nil {
			return nil, err
		}
		return file, nil
	}

	profiles := make([]*Profile, 0, len(names))
	for _, n := range names {
		profile, err := store.Read(n)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	merged, err := Merge(file, profiles)
	if err != nil {
		return nil, err
	}
	if err := validateBase(merged.Base); err != nil {
		return nil, err
	}
	return merged, nil
}

func sourceName(s sdk.Source) string {
	text, _ := s.MarshalText()
	return fmt.Sprintf("%q", text)
}

// ReadDeployedWorkshop reads the workshop definition merged with the profiles
// the existing workshop was launched with. If the profiles can no longer be
// merged, it returns the definition the workshop was built from. A workshop
// that is not launched gets the default profile only. The context must carry the project.
func (p *Project) ReadDeployedWorkshop(ctx context.Context, backend Backend, store *ProfileStore, name string) (*File, error) {
	w, err := backend.Workshop(ctx, name)
	if err != nil || w.File == nil {
		return p.ReadWorkshop(store, name, nil)
	}
	if _, err := p.workshop(name, false); err != nil {
		return nil, err
	}
	file, err := p.ReadWorkshop(store, name, w.File.Profiles)
	if err != nil {
		// A profile that went away must not break a workshop that was
		// already built with it.
		return w.File, nil //nolint:nilerr
	}
	return file, nil
}

// MarshalFile renders a definition or a profile as YAML.
func MarshalFile(file *File) ([]byte, error) {
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(file); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
