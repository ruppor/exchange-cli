// Command exchange-cli converts currencies using European Central Bank
// exchange rates from the Frankfurter API.
package main

import (
	"context"
	"os"

	appcli "github.com/N729584/exchange-cli/internal/cli"
	"github.com/charmbracelet/log"
)

func main() {
	cmd := appcli.NewCommand()
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Error(err)
		os.Exit(1)
	}
}
