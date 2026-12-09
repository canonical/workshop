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
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/canonical/workshop/client"
)

// printPlan prints the merged definitions of the workshops, separated by
// YAML document markers.
func printPlan(cli *client.Client, project *client.Project, action string, names, profiles []string) error {
	docs, err := cli.Plan(project.Id, action, names, profiles)
	if err != nil {
		return err
	}
	for i, doc := range docs {
		if i > 0 {
			fmt.Fprintln(Stdout, "---")
		}
		fmt.Fprint(Stdout, strings.TrimSuffix(doc, "\n")+"\n")
	}
	return nil
}

// profilesFromFlag tells an empty "--profile=" apart from no flag at all: the
// first replaces the profiles of a workshop with none, the second keeps them.
func profilesFromFlag(cmd *cobra.Command, profiles []string) []string {
	if cmd != nil && cmd.Flags().Changed("profile") && profiles == nil {
		return []string{}
	}
	return profiles
}

const profileFlagHelp = `Merge the named profiles into the definitions, in order; "default" always applies first.`

const planFlagHelp = "Print the merged definitions without making any changes."

type CmdProfiles struct {
	root *CmdRoot
}

func (c *CmdProfiles) Command() *cobra.Command {
	return &cobra.Command{
		Use:     "profiles",
		Short:   "List workshop profiles",
		GroupID: GrpCRUD,
		Long: `
This command lists the names of your workshop profiles. Profiles are
definition fragments stored in "~/.local/share/workshop/profiles"
that "workshop launch" and "workshop refresh" merge into workshop definitions.
`,
		Example: `
List profiles:
$ workshop profiles`,
		Args: cobra.NoArgs,
		RunE: c.Run,
	}
}

func (c *CmdProfiles) Run(cmd *cobra.Command, _ []string) error {
	cli, err := c.root.client()
	if err != nil {
		return err
	}
	names, err := cli.Profiles()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		fmt.Fprintln(Stderr, "No profiles found.")
		return nil
	}
	for _, name := range names {
		fmt.Fprintln(Stdout, name)
	}
	return nil
}

type CmdCreateProfile struct {
	root  *CmdRoot
	sdks  []string
	force bool
}

func (c *CmdCreateProfile) Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create-profile <NAME>",
		Short:   "Create a workshop profile",
		GroupID: GrpCRUD,
		Long: `
This command creates a profile in "~/.local/share/workshop/profiles".
A profile is a fragment of a workshop definition that is merged into
the definitions of workshops launched or refreshed with "--profile".
A profile named "default" is merged into every workshop.

Notes:

- SDKs are written as "name" or "name/track", for example "node/24".

- Edit the created file to set other fields such as "base" or "connections".

- Profiles are self-contained, so "connections" may only refer to SDKs
  the profile itself defines.
`,
		Example: `
Create a profile with two SDKs:
$ workshop create-profile --sdks opencode,node/24 dev-tools

Replace an existing profile:
$ workshop create-profile --force dev-tools`,
		Args: cobra.ExactArgs(1),
		RunE: c.Run,
	}
	cmd.Flags().StringSliceVar(&c.sdks, "sdks", nil,
		`Comma-separated SDKs to include, for example "opencode,node/24".`)
	cmd.Flags().BoolVar(&c.force, "force", false,
		"Overwrite the profile if it exists.")
	return cmd
}

func (c *CmdCreateProfile) Run(cmd *cobra.Command, av []string) error {
	cli, err := c.root.client()
	if err != nil {
		return err
	}
	info, err := cli.CreateProfile(av[0], c.sdks, c.force)
	if err != nil {
		return err
	}
	fmt.Fprintf(Stdout, "%q workshop profile created at %s\n", info.Name, info.Path)
	return nil
}

type CmdRemoveProfile struct {
	root *CmdRoot
}

func (c *CmdRemoveProfile) Command() *cobra.Command {
	return &cobra.Command{
		Use:     "remove-profile <NAME>",
		Short:   "Remove a workshop profile",
		GroupID: GrpCRUD,
		Long: `
This command deletes a profile. It fails if any of your workshops
was launched or refreshed with the profile, including the "default" profile.
Remove or refresh those workshops first.
`,
		Example: `
Remove the "dev-tools" profile:
$ workshop remove-profile dev-tools`,
		Args: cobra.ExactArgs(1),
		RunE: c.Run,
	}
}

func (c *CmdRemoveProfile) Run(cmd *cobra.Command, av []string) error {
	cli, err := c.root.client()
	if err != nil {
		return err
	}
	if err := cli.RemoveProfile(av[0]); err != nil {
		return err
	}
	fmt.Fprintf(Stdout, "%q workshop profile removed\n", av[0])
	return nil
}
