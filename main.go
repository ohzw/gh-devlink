// Command gh-devlink is a gh extension that links pull requests to an issue's
// Development section.
package main

import (
	"os"

	"github.com/ohzw/gh-devlink/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
