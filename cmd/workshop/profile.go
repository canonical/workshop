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

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/canonical/x-go/strutil"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/canonical/workshop/client"
	"github.com/canonical/workshop/internal/osutil"
	"github.com/canonical/workshop/internal/sdk"
	"github.com/canonical/workshop/internal/workshop"
)

type CmdCreateProfile struct {
	root *CmdRoot
	sdks []string
}

func (c *CmdCreateProfile) Command() *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "create-profile <NAME>",
		Args:    cobra.ExactArgs(1),
		Short:   "Create a workshop profile",
		GroupID: GrpCRUD,
		Long: `
Create a new workshop profile in your profiles directory, usually
~/.local/share/workshop/profiles/. The command creates the profile at
<NAME>.yaml in that directory. This fails if the profile already exists.

A profile is a fragment of a workshop definition that you maintain locally.
It adds your preferred SDKs, interface connections, and configuration
to any workshop. To apply profiles, use "workshop launch --profile" or
"workshop refresh --profile". The profile named "default" is applied
to every workshop at launch and refresh.

SDKs are specified as a comma-separated list. Each SDK entry can optionally
include a channel using the <NAME>/<CHANNEL> syntax (e.g., "node/24").
Profiles cannot include project SDKs or the sketch SDK.
`,
		Example: `
Create a profile called "my-toolkit" with the OpenCode and Node.js SDKs:
$ workshop create-profile --sdks opencode,node/24 my-toolkit`,
		RunE: c.Run,
	}

	cmd.Flags().StringSliceVar(&c.sdks, "sdks", nil, `Comma-separated list of SDKs (e.g., "opencode,node/24").`)

	return cmd
}

func (c *CmdCreateProfile) Run(cmd *cobra.Command, args []string) error {
	name := args[0]
	if err := workshop.ValidateProfileName(name); err != nil {
		return err
	}

	sdks, err := parseSdkArgs(c.sdks)
	if err != nil {
		return err
	}
	for i := range sdks {
		if sdks[i].Channel == "" {
			continue
		}
		channel, err := sdk.ParseChannel(sdks[i].Channel)
		if err != nil {
			return fmt.Errorf("%q SDK: %w", sdks[i].Name, err)
		}
		sdks[i].Channel = channel.Full().Name
	}

	profile := struct {
		Name string               `yaml:"name"`
		Sdks []workshop.SdkRecord `yaml:"sdks,omitempty"`
	}{name, sdks}

	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(profile); err != nil {
		return err
	}
	if err := encoder.Close(); err != nil {
		return err
	}

	if _, err := workshop.ParseProfile(name, out.Bytes()); err != nil {
		return fmt.Errorf("cannot create profile %q: %w", name, err)
	}

	user, env, err := osutil.CurrentUserAndEnv()
	if err != nil {
		return err
	}
	path := workshop.ProfilePath(workshop.UserDataRootDir(user.HomeDir, env), name)

	if err := writeNewFile(path, out.Bytes()); err != nil {
		return fmt.Errorf("cannot create profile %q: %w", name, err)
	}

	fmt.Fprintf(Stdout, "%q workshop profile created at %s\n", name, path)
	return nil
}

// writeNewFile writes a file, creating its directory if needed. It fails if
// the file already exists.
func writeNewFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%q already exists", path)
	} else if err != nil {
		return err
	}

	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

// profilesFlag collects the profiles given with "--profile". The list stays
// nil unless the flag is used, so that "--profile=" can clear the profiles
// applied previously.
type profilesFlag struct {
	value **[]string
}

func (f profilesFlag) String() string {
	if *f.value == nil {
		return ""
	}
	return strings.Join(**f.value, ",")
}

func (f profilesFlag) Set(s string) error {
	if *f.value == nil {
		*f.value = &[]string{}
	}
	**f.value = append(**f.value, strutil.CommaSeparatedList(s)...)
	return nil
}

func (f profilesFlag) Type() string {
	return "strings"
}

// printPlans prints the definitions that the given action would use for
// each workshop, as a stream of YAML documents.
func printPlans(cli *client.Client, projectId string, names []string, action string, profiles *[]string) error {
	plans := make([]string, 0, len(names))
	for _, name := range names {
		plan, err := cli.WorkshopPlan(projectId, name, action, profiles)
		if err != nil {
			return err
		}
		plans = append(plans, plan)
	}

	if _, err := fmt.Fprint(Stdout, strings.Join(plans, "---\n")); err != nil {
		return fmt.Errorf("cannot print plan: %w", err)
	}
	return nil
}
