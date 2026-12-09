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
	"context"
	"encoding"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"syscall"

	"github.com/canonical/workshop/internal/osutil"
	"github.com/canonical/workshop/internal/osutil/sys"
	"github.com/canonical/workshop/internal/sdk"
)

// DefaultProfile is applied first to every workshop at launch and refresh,
// if it exists.
const DefaultProfile = "default"

// MaxProfileSize limits the size of profiles read by the daemon.
const MaxProfileSize = 1 << 20

// Profile is a fragment of a workshop definition maintained by a user.
// Profiles are applied to workshop definitions at launch and refresh.
type Profile struct {
	Name string
	file *File
	// keys records the top-level fields set explicitly, to tell unset
	// fields from those set to their zero value.
	keys map[string]bool
}

// ProfileNotFoundError reports a profile missing from the profiles directory.
type ProfileNotFoundError struct {
	Name string
	Path string
}

func (e *ProfileNotFoundError) Error() string {
	return fmt.Sprintf("profile %q not found at %q", e.Name, e.Path)
}

func ProfilesDir(userDataDir string) string {
	return filepath.Join(userDataDir, "profiles")
}

func ProfilePath(userDataDir, name string) string {
	return filepath.Join(ProfilesDir(userDataDir), filename(name))
}

func ValidateProfileName(name string) error {
	if !workshopName.MatchString(name) {
		return fmt.Errorf("invalid profile name %q: must start with a letter and only include digits, lowercase letters, and hyphens joining them", name)
	}
	if len(name) > MAX_WORKSHOP_NAME_LENGTH {
		return fmt.Errorf("profile name %q too long", name)
	}
	return nil
}

// ParseProfile parses and validates the profile with the given name.
func ParseProfile(name string, data []byte) (*Profile, error) {
	if err := ValidateProfileName(name); err != nil {
		return nil, err
	}

	file, keys, err := parseDefinition(data)
	if err != nil {
		return nil, err
	}

	profile := &Profile{Name: name, file: file, keys: keys}
	if err := profile.validate(); err != nil {
		return nil, err
	}
	return profile, nil
}

// validate checks the fields of a profile in isolation. References to SDKs,
// such as plug bindings and connections, may be satisfied by the workshop
// definition or other profiles, so they are checked after merging.
func (p *Profile) validate() error {
	if p.keys["name"] && p.file.Name != p.Name {
		return fmt.Errorf(`profile %q must not be named %q in its "name" field`, p.Name, p.file.Name)
	}
	if p.keys["profiles"] {
		return errors.New(`"profiles" cannot be set in a profile`)
	}
	if p.keys["base"] && !slices.Contains(SupportedBases, p.file.Base) {
		return fmt.Errorf("base %q not supported", p.file.Base)
	}
	if err := validateCPUs(p.file.CPUs); err != nil {
		return err
	}
	if err := validateMemory(p.file.Memory); err != nil {
		return err
	}
	if err := validateDisk(p.file.Disk); err != nil {
		return err
	}
	if err := validateSdks(p.file.Sdks); err != nil {
		return err
	}
	for _, s := range p.file.Sdks {
		if s.Source == sdk.ProjectSource || s.Source == sdk.SketchSource {
			return fmt.Errorf("profile cannot include %q SDK", sdkDisplayName(s))
		}
	}
	return validateActions(p.file)
}

// ReadProfile reads the named profile from the profiles directory. As the
// daemon reads profiles on behalf of users, the profile must be a regular
// file owned by the given user, and symlinks must not escape the directory.
func ReadProfile(dir string, uid sys.UserID, name string) (*Profile, error) {
	if err := ValidateProfileName(name); err != nil {
		return nil, err
	}

	path := filepath.Join(dir, filename(name))
	notFound := &ProfileNotFoundError{Name: name, Path: path}

	root, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, notFound
	} else if err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	defer root.Close()

	// Don't block on FIFOs, they are rejected below.
	f, err := root.OpenFile(filename(name), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, notFound
	} else if err != nil && !errors.Is(err, syscall.ELOOP) && isSymlink(root, filename(name)) {
		return nil, fmt.Errorf("cannot read profile %q: %q links outside %q", name, path, dir)
	} else if err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("cannot read profile %q: %q is not a regular file", name, path)
	}
	owner, _, err := sys.FileOwner(info)
	if err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	if owner != uid {
		return nil, fmt.Errorf("cannot read profile %q: %q is not owned by the user", name, path)
	}

	// Bound the read, as the file may grow after the check above.
	data, err := io.ReadAll(io.LimitReader(f, MaxProfileSize+1))
	if err != nil {
		return nil, fmt.Errorf("cannot read profile %q: %w", name, err)
	}
	if len(data) > MaxProfileSize {
		return nil, fmt.Errorf("cannot read profile %q: %q is larger than %d bytes", name, path, MaxProfileSize)
	}

	profile, err := ParseProfile(name, data)
	if err != nil {
		return nil, fmt.Errorf("invalid profile %q: %w", path, err)
	}
	return profile, nil
}

func isSymlink(root *os.Root, name string) bool {
	info, err := root.Lstat(name)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// ReadProfiles reads the profiles to apply to a workshop, in order: the
// default profile, if it exists, followed by the selected profiles.
// Repeated names are only applied once.
func ReadProfiles(dir string, uid sys.UserID, selected []string) ([]*Profile, error) {
	profiles := make([]*Profile, 0, len(selected)+1)

	profile, err := ReadProfile(dir, uid, DefaultProfile)
	if err == nil {
		profiles = append(profiles, profile)
	} else if _, ok := errors.AsType[*ProfileNotFoundError](err); !ok {
		return nil, err
	}

	for _, name := range selected {
		if slices.ContainsFunc(profiles, func(p *Profile) bool { return p.Name == name }) {
			continue
		}
		profile, err := ReadProfile(dir, uid, name)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

// SelectProfiles returns the profiles selected for a workshop. If no
// profiles are requested (nil), the workshop keeps the profiles applied
// previously, except for the default profile which is applied implicitly.
func SelectProfiles(applied []string, requested *[]string) []string {
	if requested != nil {
		return *requested
	}
	return slices.DeleteFunc(slices.Clone(applied), func(name string) bool {
		return name == DefaultProfile
	})
}

// fragment is a workshop definition or profile taking part in a merge.
type fragment struct {
	// origin describes the fragment in error messages.
	origin string
	file   *File
	keys   map[string]bool
}

// LatestWorkshop reads the named workshop definition from the project and
// applies the default profile and the profiles selected when the workshop was
// last launched or refreshed, if it exists. The context must hold the user
// and the project ID.
func LatestWorkshop(ctx context.Context, backend Backend, project Project, name string) (*File, error) {
	username, ok := ctx.Value(ContextUser).(string)
	if !ok {
		return nil, fmt.Errorf("context key %s not found", ContextUser)
	}
	usr, env, err := osutil.UserAndEnv(username)
	if err != nil {
		return nil, err
	}

	var applied []string
	wp, err := backend.Workshop(ctx, name)
	if err == nil {
		applied = wp.File.Profiles
	} else if !errors.Is(err, ErrWorkshopNotLaunched) {
		return nil, err
	}

	return project.WorkshopWithProfiles(usr, UserDataRootDir(usr.HomeDir, env), name, SelectProfiles(applied, nil))
}

// WorkshopWithProfiles reads the named workshop definition and applies the
// user's default profile and selected profiles to it.
func (w *Project) WorkshopWithProfiles(usr *user.User, userDataDir, name string, selected []string) (*File, error) {
	uid, _, err := osutil.UidGid(usr)
	if err != nil {
		return nil, err
	}

	profiles, err := ReadProfiles(ProfilesDir(userDataDir), uid, selected)
	if err != nil {
		return nil, err
	}
	return w.ComposedWorkshop(name, profiles)
}

// ComposedWorkshop reads the named workshop definition and applies the given
// profiles to it.
func (w *Project) ComposedWorkshop(name string, profiles []*Profile) (*File, error) {
	file, keys, err := w.workshop(name)
	if err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		return file, nil
	}

	fragments := make([]fragment, 0, len(profiles)+1)
	for _, p := range profiles {
		fragments = append(fragments, fragment{origin: fmt.Sprintf("profile %q", p.Name), file: p.file, keys: p.keys})
	}
	fragments = append(fragments, fragment{origin: fmt.Sprintf("workshop %q", name), file: file, keys: keys})

	merged, err := mergeFragments(fragments)
	if err != nil {
		return nil, fmt.Errorf("cannot apply profiles: %w", err)
	}
	for _, p := range profiles {
		merged.Profiles = append(merged.Profiles, p.Name)
	}

	if err := ValidateFile(merged); err != nil {
		return nil, fmt.Errorf("cannot apply profiles: %w", err)
	}
	return merged, nil
}

// mergeFragments merges the given fragments, the workshop definition being
// the last one. Fields set by several fragments must agree. SDKs are ordered
// by their first appearance.
func mergeFragments(fragments []fragment) (*File, error) {
	def := fragments[len(fragments)-1].file
	merged := &File{Name: def.Name}

	var err error
	if merged.Base, err = mergeField(fragments, "base", func(f *File) string { return f.Base }); err != nil {
		return nil, err
	}
	if merged.Runtime, err = mergeField(fragments, "runtime", func(f *File) Runtime { return f.Runtime }); err != nil {
		return nil, err
	}
	if merged.CPUs, err = mergeField(fragments, "cpus", func(f *File) int { return f.CPUs }); err != nil {
		return nil, err
	}
	if merged.Memory, err = mergeField(fragments, "memory", func(f *File) string { return f.Memory }); err != nil {
		return nil, err
	}
	if merged.Disk, err = mergeField(fragments, "disk", func(f *File) string { return f.Disk }); err != nil {
		return nil, err
	}
	if merged.Sdks, err = mergeSdks(fragments); err != nil {
		return nil, err
	}
	merged.Connections = mergeConnections(fragments)
	if merged.Actions, err = mergeActions(fragments); err != nil {
		return nil, err
	}
	return merged, nil
}

func mergeField[T comparable](fragments []fragment, key string, get func(*File) T) (T, error) {
	var value T
	var from *fragment
	for i := range fragments {
		frag := &fragments[i]
		if !frag.keys[key] {
			continue
		}
		v := get(frag.file)
		if from == nil {
			value, from = v, frag
		} else if v != value {
			return value, fmt.Errorf("%s sets %q to %s, but %s sets it to %s",
				from.origin, key, quoteValue(value), frag.origin, quoteValue(v))
		}
	}
	return value, nil
}

func quoteValue(v any) string {
	if m, ok := v.(encoding.TextMarshaler); ok {
		if text, err := m.MarshalText(); err == nil {
			return strconv.Quote(string(text))
		}
	}
	return strconv.Quote(fmt.Sprint(v))
}

func mergeSdks(fragments []fragment) ([]SdkRecord, error) {
	var merged []SdkRecord
	origins := make(map[string]string)
	for _, frag := range fragments {
		for _, rec := range frag.file.Sdks {
			idx := slices.IndexFunc(merged, func(s SdkRecord) bool { return s.Name == rec.Name })
			if idx < 0 {
				rec.Plugs = maps.Clone(rec.Plugs)
				rec.Slots = maps.Clone(rec.Slots)
				merged = append(merged, rec)
				recordOrigins(origins, rec, frag.origin)
				continue
			}

			if err := mergeSdk(&merged[idx], rec, origins, frag.origin); err != nil {
				return nil, err
			}
		}
	}
	return merged, nil
}

func recordOrigins(origins map[string]string, rec SdkRecord, origin string) {
	origins[rec.Name] = origin
	for name := range rec.Plugs {
		origins[plugKey(rec.Name, "plug", name)] = origin
	}
	for name := range rec.Slots {
		origins[plugKey(rec.Name, "slot", name)] = origin
	}
}

func plugKey(sk, kind, name string) string {
	return sk + "/" + kind + "/" + name
}

func mergeSdk(merged *SdkRecord, rec SdkRecord, origins map[string]string, origin string) error {
	if a, b := sdkSpec(*merged), sdkSpec(rec); a != b {
		return fmt.Errorf("%s requires SDK %q, but %s requires %q", origins[merged.Name], a, origin, b)
	}

	for _, name := range slices.Sorted(maps.Keys(rec.Plugs)) {
		plug := rec.Plugs[name]
		key := plugKey(rec.Name, "plug", name)
		existing, ok := merged.Plugs[name]
		if !ok {
			if merged.Plugs == nil {
				merged.Plugs = make(map[string]PlugOrBind)
			}
			merged.Plugs[name] = plug
			origins[key] = origin
		} else if !equalPlugs(name, existing, plug) {
			return fmt.Errorf("%s and %s define plug %q differently",
				origins[key], origin, PlugRef{Sdk: rec.Name, Name: name}.String())
		}
	}

	for _, name := range slices.Sorted(maps.Keys(rec.Slots)) {
		slot := rec.Slots[name]
		key := plugKey(rec.Name, "slot", name)
		existing, ok := merged.Slots[name]
		if !ok {
			if merged.Slots == nil {
				merged.Slots = make(map[string]any)
			}
			merged.Slots[name] = slot
			origins[key] = origin
		} else if !equalDefinitions("slot", name, existing, slot) {
			return fmt.Errorf("%s and %s define slot %q differently",
				origins[key], origin, SlotRef{Sdk: rec.Name, Name: name}.String())
		}
	}
	return nil
}

func equalPlugs(name string, a, b PlugOrBind) bool {
	if a.Bind != nil || b.Bind != nil {
		return a.Bind != nil && b.Bind != nil && *a.Bind == *b.Bind
	}
	return equalDefinitions("plug", name, a.Plug, b.Plug)
}

// equalDefinitions reports whether two inline plug or slot definitions are
// equivalent once normalized. Invalid definitions are compared as is.
func equalDefinitions(plugOrSlot, name string, a, b any) bool {
	ifaceA, labelA, attrsA, errA := sdk.NormalizePlugOrSlot(plugOrSlot, name, a)
	ifaceB, labelB, attrsB, errB := sdk.NormalizePlugOrSlot(plugOrSlot, name, b)
	if errA != nil || errB != nil {
		return reflect.DeepEqual(a, b)
	}
	return ifaceA == ifaceB && labelA == labelB && reflect.DeepEqual(attrsA, attrsB)
}

// sdkSpec identifies an SDK's source and channel, using the channel's full
// form. A store SDK with no channel tracks "latest/stable".
func sdkSpec(s SdkRecord) string {
	name := sdkDisplayName(s)
	channel := s.Channel
	if channel == "" && s.Source == sdk.StoreSource {
		channel = "stable"
	}
	if channel == "" {
		return name
	}
	if ch, err := sdk.ParseChannel(channel); err == nil {
		channel = ch.Full().Name
	}
	return name + "/" + channel
}

func sdkDisplayName(s SdkRecord) string {
	switch s.Source {
	case sdk.TrySource:
		return "try-" + s.Name
	case sdk.ProjectSource:
		return "project-" + s.Name
	default:
		return s.Name
	}
}

func mergeConnections(fragments []fragment) []Connection {
	var merged []Connection
	for _, frag := range fragments {
		for _, conn := range frag.file.Connections {
			if !slices.Contains(merged, conn) {
				merged = append(merged, conn)
			}
		}
	}
	return merged
}

func mergeActions(fragments []fragment) (map[string]Action, error) {
	var merged map[string]Action
	origins := make(map[string]string)
	for _, frag := range fragments {
		for _, name := range slices.Sorted(maps.Keys(frag.file.Actions)) {
			action := frag.file.Actions[name]
			existing, ok := merged[name]
			if !ok {
				if merged == nil {
					merged = make(map[string]Action)
				}
				merged[name] = action
				origins[name] = frag.origin
			} else if existing.String() != action.String() {
				return nil, fmt.Errorf("%s and %s define action %q differently", origins[name], frag.origin, name)
			}
		}
	}
	return merged, nil
}
