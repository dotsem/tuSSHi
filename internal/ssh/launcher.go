// Package ssh manages command execution for native SSH interactive client sessions.
package ssh

import "os/exec"

// Why: the alias is passed as a positional parameter, so the shell never parses it as code.
const connectScript = `printf '\ntuSSHi connecting to \033[1;35m%s\033[0m...\n><>   ><>   ><>   ><>   ><>   ><>\n' "$1"; exec ssh -- "$1"`

// NewSSHCommand constructs an exec.Cmd configured to launch the native ssh client
// for the given host alias. Since standard input, output, and error will be bound
// directly to the terminal, the user will experience the native interactive SSH session.
func NewSSHCommand(alias string) *exec.Cmd {
	// #nosec G204 - the script is constant and the alias is only a positional argument
	return exec.Command("bash", "-c", connectScript, "bash", alias)
}
