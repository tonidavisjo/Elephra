// Package cmds implements pachctl commands for the admin service.
package cmds

import (
	"fmt"
	"os"

	"github.com/elephra/elephra/v2/src/admin"
	"github.com/elephra/elephra/v2/src/internal/cmdutil"
	"github.com/elephra/elephra/v2/src/internal/errors"
	"github.com/elephra/elephra/v2/src/internal/pachctl"

	"github.com/spf13/cobra"
)

// Cmds returns a slice containing admin commands.
func Cmds(pachctlCfg *pachctl.Config) []*cobra.Command {
	var commands []*cobra.Command

	var raw bool
	var output string
	outputFlags := cmdutil.OutputFlags(&raw, &output)

	inspectCluster := &cobra.Command{
		Short: "Returns info about the Elephra cluster",
		Long:  "Returns info about the Elephra cluster",
		Run: cmdutil.RunFixedArgs(0, func(cmd *cobra.Command, args []string) (retErr error) {
			ctx := cmd.Context()
			c, err := pachctlCfg.NewOnUserMachine(ctx, false)
			if err != nil {
				return err
			}
			defer errors.Close(&retErr, c, "close client")
			if ci, ok := c.ClusterInfo(); ok {
				if raw {
					return errors.EnsureStack(cmdutil.Encoder(output, os.Stdout).EncodeProto(ci))
				} else {
					fmt.Println(ci.Id)
				}
			} else {
				// This should never happen; NewOnUserMachine will error.
				fmt.Fprintf(os.Stderr, "no ClusterInfo received after creating client")
			}
			return nil
		}),
	}
	inspectCluster.Flags().AddFlagSet(outputFlags)
	commands = append(commands, cmdutil.CreateAlias(inspectCluster, "inspect cluster"))

	var reason string
	restartElephra := &cobra.Command{
		Short: "Schedules all Elephra pods to restart as soon as possible.",
		Long: "Schedules all Elephra pods to restart as soon as possible.  " +
			"All ongoing work will be lost.",
		Run: cmdutil.RunFixedArgs(0, func(cmd *cobra.Command, args []string) (retErr error) {
			c, err := pachctlCfg.NewOnUserMachine(cmd.Context(), false)
			if err != nil {
				return err
			}
			defer errors.Close(&retErr, c, "close client")
			if _, err := c.AdminAPIClient.RestartElephra(c.Ctx(), &admin.RestartElephraRequest{
				Reason: reason,
			}); err != nil {
				return errors.Wrap(err, "call RestartElephra")
			}
			fmt.Fprintf(os.Stderr, "restart requested ok\n")
			return nil
		}),
	}
	restartElephra.Flags().StringVarP(&reason, "reason", "r", "", "The reason that you're restarting Elephra.")
	commands = append(commands, cmdutil.CreateAlias(restartElephra, "restart cluster"))

	return commands
}
