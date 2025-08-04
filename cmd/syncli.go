/*
Copyright © 2025 NDUKWE C. ARMSTRONG <EMAIL ADDRESS>
*/

package cmd

import (
	"fmt"
	"log"

	"github.com/armstrong99/armspk/utils"
	"github.com/spf13/cobra"
)

// syncliCmd represents the syncli command
var syncliCmd = &cobra.Command{
	Use:   "syncli",
	Short: "This command is used to synchronize $PATH between two shells",
	Run: func(cmd *cobra.Command, args []string) {

		if !utils.IsShellAvailable(args[0]) || !utils.IsShellAvailable((args[1])) {
			log.Fatalf("One or both of the specified shells (%s, %s) are not available on this system.", args[0], args[1])
		}

		fmt.Printf("Synchronizing $PATH between %s and %s...\n", args[0], args[1])

		Shell.SynCli(args[1], args[0])

		fmt.Println("Synchronization complete.")

		fmt.Println("You may need to restart your terminal or source your shell configuration files for changes to take effect.")

	},
}

func init() {
	rootCmd.AddCommand(syncliCmd)
}
