/*
Copyright © 2025 NDUKWE C. ARMSTROONG <ARMSTRONG.NDUKWE@GMAIL.COM>
*/
package cmd

import (
	"os"
	"runtime"

	"github.com/armstrong99/armspk/cmd/platform/shared"
	"github.com/armstrong99/armspk/cmd/platform/unix"
	"github.com/armstrong99/armspk/cmd/platform/win"
	"github.com/spf13/cobra"
)

var Shell shared.ShellAdapter

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Version: "v0.9.0",
	Use:     "armspk",
	Short:   "A brief description of your application",
	Long: `Armspk is a tool to find and manage packages across different shells and environments.
It helps you locate binaries, check versions, and ensure compatibility across various systems.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	if runtime.GOOS == "windows" {
		Shell = win.WinAdapter{}
	} else {
		Shell = unix.UnixAdapter{}
	}
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
