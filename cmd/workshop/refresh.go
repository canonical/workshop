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
	"errors"
	"fmt"
	"strings"

	"github.com/canonical/x-go/strutil"
	"github.com/spf13/cobra"

	"github.com/canonical/workshop/client"
)

type CmdRefresh struct {
	waitMixin
	root        *CmdRoot
	WaitOnError bool
	Continue    bool
	Abort       bool
	Plan        bool
	Profiles    *[]string
}

func (c *CmdRefresh) Command() *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "refresh <WORKSHOP>...",
		Short:   "Update workshops according to their definitions",
		GroupID: GrpCRUD,
		Long: `
This command updates the workshops listed as arguments. For each workshop,
it checks the workshop definition and applies any required updates
to the base image, SDKs, and interface connections:

- Connections added at runtime with "workshop connect" are preserved,
  as long as their plugs and slots still exist in the new definition.

- A connection removed with "workshop disconnect" without "--forget"
  stays disconnected after refresh.

The "--wait-on-error" option pauses the refresh if an error occurs.
Thus, you can fix the error and resume the operation or abort and revert it.
This option can only be used with a single workshop.
If multiple workshops are listed and an error occurs,
the operation is aborted and reverted for all of them.
Also, if you change the workshop definition while fixing the error,
you must abort the operation and restart from scratch.

The "--profile" option replaces the profiles applied to the workshops,
in the order listed; "--profile=" removes them. Otherwise, the workshops
keep the profiles they were launched or last refreshed with. The profile
named "default" is always applied first, if it exists. To create
a profile, use "workshop create-profile".

The "--plan" option prints the workshop definitions that would be used
after applying profiles, without refreshing the workshops.

Notes:

- The workshop must be "Ready" to be refreshed. Throughout
  the refresh, all affected workshops remain unavailable for other changes.

- Updated and newly added SDKs are installed in the order
  they are listed in the workshop definition.

- To construct a newly defined workshop, use "workshop launch" instead.

`,
		Example: `
Refresh the "nimble" and "jazzy" workshops in the current project directory:
$ workshop refresh nimble jazzy

The name is optional if the project has only one workshop:
$ workshop refresh

Refresh workshop, but pause on any errors (won't accept multiple workshops):
$ workshop refresh --wait-on-error

After refresh paused on error, abort the operation:
$ workshop refresh --abort

After refresh paused on error and the workshop was fixed,
continue the operation:
$ workshop refresh --continue

Refresh the "dev" workshop, replacing its profiles with "go":
$ workshop refresh --profile=go dev

Print the "dev" workshop definition after applying its profiles:
$ workshop refresh --plan dev`,
		RunE:              c.Run,
		ValidArgsFunction: c.root.completeWorkshopNames([]string{"Ready", "Waiting"}),
	}

	cmd.PersistentFlags().BoolVar(&c.WaitOnError, "wait-on-error",
		false,
		`Pause the operation on error; to resume, use "--continue" or "--abort".`)
	cmd.PersistentFlags().BoolVar(&c.Continue, "continue",
		false,
		"Continue the previously paused operation.")
	cmd.PersistentFlags().BoolVar(&c.Abort, "abort",
		false,
		"Abort the previously paused operation, reverting any changes.")
	cmd.PersistentFlags().BoolVar(&c.NoWait, "no-wait",
		false,
		"Return the change ID, don't wait for the operation to finish.")
	cmd.PersistentFlags().BoolVar(&c.verbose, "verbose",
		false,
		"Combine stdout and stderr output from hooks.")
	cmd.PersistentFlags().Var(profilesFlag{&c.Profiles}, "profile",
		`Comma-separated list of profiles to apply after the "default" profile.`)
	cmd.PersistentFlags().BoolVar(&c.Plan, "plan",
		false,
		"Print the workshop definitions after applying profiles, without refreshing.")

	cmd.MarkFlagsMutuallyExclusive("abort", "continue", "wait-on-error", "plan")
	cmd.MarkFlagsMutuallyExclusive("plan", "no-wait")
	cmd.MarkFlagsMutuallyExclusive("profile", "abort")
	cmd.MarkFlagsMutuallyExclusive("profile", "continue")

	return cmd
}

func workshopName(name string) string {
	// Check if the name contains an SDK reference.
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '/' })
	if len(parts) > 1 {
		return parts[0]
	}
	return name
}

func (c *CmdRefresh) RunRefresh(cli *client.Client, project *client.Project, av []string) (*client.Change, error) {
	mode := "transactional"
	if c.WaitOnError {
		mode = "wait-on-error"
	}
	if c.Continue {
		mode = "continue"
	}
	if c.Abort {
		mode = "abort"
	}

	option := ""
	if mode == "transactional" || mode == "wait-on-error" {
		option = "update"
	}

	changeId, err := cli.Refresh(project.Id, av, mode, option, c.verbose, c.Profiles)
	if err != nil {
		return nil, err
	}

	return c.wait(cli, changeId)
}

// waitingChangeError renders the message for an abort or continue requested
// when no refresh is in progress to resume.
func (c *CmdRefresh) waitingChangeError() error {
	verb := "abort"
	if c.Continue {
		verb = "continue"
	}
	return fmt.Errorf("cannot %s: no refresh in progress", verb)
}

func (c *CmdRefresh) Run(cmd *cobra.Command, av []string) error {
	cli, err := c.root.client()
	if err != nil {
		return err
	}

	project, err := cli.Project(c.root.project())
	if err != nil {
		return err
	}

	av = strutil.Deduplicate(av)
	if len(av) == 0 {
		name, err := cli.SingleWorkshopName(project)
		if err != nil {
			return err
		}
		av = []string{name}
	}

	if c.Plan {
		return printPlans(cli, project.Id, av, "refresh", c.Profiles)
	}

	chg, err := c.RunRefresh(cli, project, av)

	var conflictErr client.ChangeConflictError
	switch {
	case err == nil:
		// The refresh ran to completion.
		fmt.Fprintf(Stdout, "%s refreshed\n", strutil.Quoted(av))
	case errors.Is(err, errNoWait):
		// --no-wait returned the change ID without waiting; nothing to report.
	case errors.As(err, &conflictErr) && conflictErr.ChangeKind == "refresh":
		// Rejected before starting: another refresh is already paused on error.
		return fmt.Errorf(
			"cannot refresh %[1]q; another refresh change is waiting on error",
			conflictErr.Workshop,
		)
	case errors.As(err, &conflictErr):
		// Rejected before starting: a non-refresh change is blocking the workshop.
		return fmt.Errorf(
			"cannot refresh %[1]q: %[2]s change is in progress",
			conflictErr.Workshop,
			conflictErr.ChangeKind,
		)
	case client.IsNoUpdatesAvailable(err):
		// The workshops already match their definitions.
		fmt.Fprintf(Stdout, "no updates available for %s\n", strutil.Quoted(av))
	case errors.Is(err, errUndone):
		// An explicit --abort reverted the paused refresh cleanly.
		fmt.Fprintf(Stdout, "%s refresh aborted\n", strutil.Quoted(av))
	case errors.Is(err, client.ErrorNoWaitingChange):
		return c.waitingChangeError()
	case errors.As(err, &conflictErr):
		return fmt.Errorf(
			"cannot refresh %[1]q: %[2]s change is in progress",
			conflictErr.Workshop,
			conflictErr.ChangeKind,
		)
	case errors.Is(err, errWaitOnError):
		// This refresh hit an error and paused under --wait-on-error.
		w := workshopName(av[0])
		return fmt.Errorf(`
cannot refresh %[1]q; paused
To view details: "workshop tasks %[2]s"

To abort and undo: "workshop refresh --abort %[1]s"
Otherwise, resolve the error, then run "workshop refresh --continue %[1]s"`[1:],
			w,
			chg.ID,
		)
	case chg != nil:
		// This refresh hit an error in transactional mode and was aborted.
		return fmt.Errorf(`
cannot refresh %s; aborted
To view details: "workshop tasks %s"`[1:],
			strutil.Quoted(av),
			chg.ID,
		)
	default:
		// The request failed before any change ran; surface the cause.
		return fmt.Errorf("cannot refresh %s: %w", strutil.Quoted(av), err)
	}

	return nil
}
