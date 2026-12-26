// Command yup-echo writes its arguments.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-echo"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `echo [STRING]...

Write the STRING(s) to standard output, separated by single spaces.`

func program() cli.Program[cli.None] {
	return cli.Program[cli.None]{
		Name:     "echo",
		Summary:  "display a line of text",
		Synopsis: synopsis,
		Build:    build,
		Operands: cli.OperandsOnly,
	}
}

// build writes the operands.
func build(inv cli.Invocation[cli.None]) (cli.Source, cli.Command, error) {
	words := make([]command.Text, len(inv.Operands))
	for i, operand := range inv.Operands {
		words[i] = command.Text(operand)
	}
	return command.Echo(words...), nil, nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
