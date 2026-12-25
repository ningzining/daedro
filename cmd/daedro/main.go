package main

import (
	"fmt"
	"os"

	"daedro/internal/cli"
)

func main() {
	root := cli.NewRootCmd()
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "daedro: %v\n", err)
		os.Exit(1)
	}
}
