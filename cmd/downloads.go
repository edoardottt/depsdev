/*

depsdev - CLI client for deps.dev API.
Free access to dependencies, licenses, advisories, and other critical health and security signals for open source package versions.


@author: edoardottt, https://edoardottt.com/

@repository: https://github.com/edoardottt/depsdev

@license: https://github.com/edoardottt/depsdev/blob/main/LICENSE

*/

package cmd

import (
	"fmt"
	"log"

	"github.com/edoardottt/depsdev/pkg/input"
	"github.com/edoardottt/depsdev/pkg/output"
	"github.com/spf13/cobra"
)

// downloadsCmd represents the downloads command when called with downloads subcommand.
var downloadsCmd = &cobra.Command{
	Use:   "downloads package-manager package-name",
	Short: "Get download statistics for a package",
	Long: `Returns download statistics for a package, as reported by its upstream registry.
Which statistics are available depends on the package manager: all-time downloads
are reported for cargo, nuget and rubygems, downloads over the last 30 days for npm and pypi.`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) < minArgsTwo {
			return fmt.Errorf("%s %w", "two", input.ErrArgumentsLeast)
		}

		if !input.IsValidPackageManager(args[0], input.AllValidPackageManagers) {
			return input.ErrInvalidPackageManager
		}

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		d, err := api.GetPackageDownloadStats(args[0], args[1])
		if err != nil {
			log.Fatal(err)
		}

		dJSON, err := output.IndentJSON(d)
		if err != nil {
			log.Fatal(err.Error())
		}

		fmt.Println(dJSON)
	},
}
