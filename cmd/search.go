/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// searchCmd represents the search command
var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Find all installations of a binary across your path",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		binary := args[0]
		showVersions, _ := cmd.Flags().GetBool("showVersions")

		Shell.Search(binary, showVersions)
	},
}

func init() {

	rootCmd.AddCommand(searchCmd)

	searchCmd.Flags().Bool("showVersions", false, "Also print the version of the binary if found")
}
