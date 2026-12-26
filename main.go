// Command yup-echo writes its arguments.
package main

import (
	"github.com/gloo-foo/cli"

	"github.com/yupsh/yup-echo/program"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() { cli.Main(program.New(), version, cli.ThisProcess()) }
