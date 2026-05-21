package main

import (
	"fmt"
	"os"

	"github.com/g0p43r/goscaf/internal/cli"
)

func main() {
	if err := cli.NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
