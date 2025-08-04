package win

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/armstrong99/armspk/utils"
)

type WinAdapter struct{}

func (w WinAdapter) GetPaths(shell string) ([]string, error) {
	return []string{}, errors.New("-armspk- not available for windows OS's yet yet")
}

func (w WinAdapter) SynCli(shellW, shellN string) ([]string, error) {

	return []string{"XXXXXXXXXX"}, errors.New("win OS not supported")
}

func (w WinAdapter) Search(binary string, shouldShowVersion bool) {
	visited := map[string]string{}

	for _, shell := range utils.ShellsList() {
		fmt.Printf("\n🔍 Checking in %s shell...\n", shell)

		// Use `which` to find the binary in the shell's $PATH
		out, err := exec.Command(shell, "-c", "where "+binary).Output()

		if err != nil {
			continue // Binary not found in this shell
		}

		fullPath := strings.TrimSpace(string(out))

		if _, err := os.Stat(fullPath); err == nil {

			visited[shell] = fullPath

			if shouldShowVersion {
				WinPrintVersions(fullPath, shell)
			}

			fmt.Printf("\t✅ Found in %s: %s\n", shell, fullPath)
		}

		if len(visited) == 0 {
			fmt.Printf("\n❌ -%s- not found in any shell\n", binary)
		}
	}

	fmt.Printf("\n❌ executable -%s- not found in any shell", binary)
}

func WinPrintVersions(fullPath, shell string) {
	versionFlags := [][]string{
		{"--version"},
		{"-version"},
		{"-v"},
		{"version"},
	}

	var (
		versionOut []byte
		err        error
	)

	for _, flags := range versionFlags {
		cmd := fmt.Sprintf("%s %s", fullPath, strings.Join(flags, " "))
		versionOut, err = exec.Command(shell, "-Command", cmd).Output()
		if err == nil {
			fmt.Printf("\t 📰 Version (%s via %s): %s\n",
				strings.Join(flags, " "),
				shell,
				strings.TrimSpace(string(versionOut)))
			break
		}
	}
}
