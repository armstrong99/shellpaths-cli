package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

var WinShells = []string{"powershell", "pwsh", "cmd"}

var UnixShells = []string{"sh", "bash", "zsh", "ksh", "dash", "fish", "tcsh", "csh"}

func ShellsList() []string {
	if runtime.GOOS == "windows" {
		return WinShells
	}
	return UnixShells
}

func IsShellAvailable(shell string) bool {
	shells := ShellsList()
	return slices.Contains(shells, shell)
}

func GetShellCommands(shell string) (string, error) {
	if !IsShellAvailable(shell) {
		return "", nil
	}

	switch shell {
	case "sh", "bash", "dash", "ksh":
		return "echo $PATH", nil
	case "zsh":
		return "print -r -- $PATH", nil
	case "fish":
		// Join path list into colon-separated string
		return "string join : $PATH", nil
	case "tcsh", "csh":
		// Quote elements and replace spaces with colons
		return `echo $path:q | tr ' ' ':'`, nil
	default:
		return "", fmt.Errorf("unsupported shell: %s", shell)
	}
}

func GetShellPath(shell, command string) ([]string, error) {
	out, err := exec.Command(shell, "--login", "-i", "-c", command).Output()
	if err != nil {
		return nil, err
	}

	path := strings.TrimSpace(string(out))
	if path == "" {
		return nil, nil
	}
	return strings.Split(path, ":"), nil
}

func MergePaths(paths1, paths2 []string) []string {
	seen := map[string]bool{}
	var result []string

	for _, p := range append(paths1, paths2...) {
		clean := filepath.Clean(p)
		if clean == "." || clean == "/" || seen[clean] {
			continue
		}
		seen[clean] = true
		result = append(result, clean)
	}

	return result
}

// add strict flags for writting to sh and dash shells & back up plans also even with strict flags
// merged := mergePaths(newPaths, currentShellPaths)
// joined := strings.Join(merged, ":")

func GenerateExportCommand(shell, pathStr string, merged []string) (string, error) {
	switch shell {
	case "bash", "sh", "dash", "ksh":
		return fmt.Sprintf(`export PATH="%s"`, pathStr), nil
	case "zsh":
		return fmt.Sprintf(`export PATH="%s"`, pathStr), nil
	case "fish":
		return fmt.Sprintf(`set -gx PATH %s`, strings.Join(merged, " ")), nil
	case "tcsh", "csh":
		return fmt.Sprintf(`setenv PATH "%s"`, pathStr), nil
	default:
		return "", fmt.Errorf("unsupported shell: %s", shell)
	}
}

func GetShellRCFile(shell string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch shell {
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "fish":
		return filepath.Join(home, ".config/fish/config.fish"), nil
	case "tcsh":
		return filepath.Join(home, ".tcshrc"), nil
	case "csh":
		return filepath.Join(home, ".cshrc"), nil
	case "ksh":
		return filepath.Join(home, ".kshrc"), nil
	case "sh", "dash":
		return "", nil // usually not interactive
	default:
		return "", fmt.Errorf("unsupported shell: %s", shell)
	}
}

func WriteExportCommandToRC(shell, command string) error {
	rcFile, err := GetShellRCFile(shell)
	if err != nil || rcFile == "" {
		return err
	}

	// Read existing content
	content, err := os.ReadFile(rcFile)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	lines := strings.Split(string(content), "\n")
	startTag := "# >>> PATH managed by tool >>>"
	endTag := "# <<< PATH managed by tool <<<"

	// Remove any old block
	var newLines []string
	skip := false
	for _, line := range lines {
		if strings.TrimSpace(line) == startTag {
			skip = true
			continue
		}
		if strings.TrimSpace(line) == endTag {
			skip = false
			continue
		}
		if !skip {
			newLines = append(newLines, line)
		}
	}

	// Add new block
	newBlock := []string{
		startTag,
		command,
		endTag,
	}
	newLines = append(newLines, newBlock...)

	// Write back
	return os.WriteFile(rcFile, []byte(strings.Join(newLines, "\n")+"\n"), 0644)
}
