package shared

type ShellAdapter interface {
	Search(binary string, shouldShowVersion bool) // Search returns the PATH(binary) environment variable for the shell.
	GetPaths(shell string) ([]string, error)
	SynCli(shellW, shellN string) ([]string, error)
}
