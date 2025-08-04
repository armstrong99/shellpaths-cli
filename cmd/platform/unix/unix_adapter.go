package unix

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/armstrong99/armspk/utils"
)

type UnixAdapter struct{}

func (u UnixAdapter) GetPaths(shell string) ([]string, error) {
	out, err := exec.Command(shell, "-c", "echo $PATH").Output()

	if err != nil {
		return []string{fmt.Sprintf("\t ❌ %s not available: \n", shell)}, err
	}

	paths := filepath.SplitList(strings.TrimSpace((string(out))))

	return paths, nil
}

func (u UnixAdapter) SynCli(shellW, shellN string) ([]string, error) {
	shellWcmd, errorW := utils.GetShellCommands(shellW)

	shellNcmd, errorN := utils.GetShellCommands(shellN)

	if errorN != nil || errorW != nil {
		return []string{""}, fmt.Errorf("failed to get shell commands for %s: %w", shellW, errorN)
	}

	paths1, err1 := utils.GetShellPath(shellW, shellWcmd)

	paths2, err2 := utils.GetShellPath(shellN, shellWcmd)

	if err1 != nil {
		return []string{""}, fmt.Errorf("failed to get paths for %s: %w", shellW, err1)
	}

	if err2 != nil {
		return []string{""}, fmt.Errorf("failed to get paths for %s: %w", shellN, err2)
	}

	fmt.Printf("\nSynchronizing paths between shells... -%s- --%s-- count/--%v \n\n ", shellN, shellNcmd, len(paths2))

	for _, path := range paths2 {
		print(path, "\n")
	}

	fmt.Printf("\nSynchronizing paths between shells... -%s- --%s-- count/--%v \n \n ", shellW, shellWcmd, len(paths1))
	for _, path := range paths1 {
		print(path, "\n")
	}
	return paths1, nil
}

func (u UnixAdapter) Search(binary string, shouldShowVersion bool) {
	visited := map[string]string{}

	for _, shell := range utils.ShellsList() {
		fmt.Printf("\n🔍 Checking in %s shell...\n", shell)

		// Use `which` to find the binary in the shell's $PATH
		out, err := exec.Command(shell, "-c", "which "+binary).Output()
		if err != nil {
			continue // Binary not found in this shell
		}

		fullPath := strings.TrimSpace(string(out))

		if _, err := os.Stat(fullPath); err == nil {

			visited[shell] = fullPath

			if shouldShowVersion {
				UnixPrintVersions(fullPath, shell)
			}

			fmt.Printf("\t✅ Found in %s: %s\n", shell, fullPath)
		}

		if len(visited) == 0 {
			fmt.Printf("\n❌ -%s- not found in any shell\n", binary)
		}
	}

	fmt.Printf("binary %s not found in any shell", binary)
}

func UnixPrintVersions(fullPath, shell string) {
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
		// Run command through the specified shell
		cmd := fmt.Sprintf("%s %s", fullPath, strings.Join(flags, " "))
		versionOut, err = exec.Command(shell, "-c", cmd).Output()
		if err == nil {
			fmt.Printf("\t 📰 Version (%s via %s): %s\n",
				strings.Join(flags, " "),
				shell,
				strings.TrimSpace(string(versionOut)))
			break
		}
	}

	if err != nil {
		fmt.Printf("\t ⚠️ %s failed to get version: %v\n", shell, err)
	}
}
