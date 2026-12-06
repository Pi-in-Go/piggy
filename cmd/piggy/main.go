package main

import (
	"os"

	"github.com/Pi-in-Go/piggy/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], nil))
}
