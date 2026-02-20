package main

import (
	"bandcandy/bandcandy/cmd"
	"fmt"
	"os"
)

func main() {
	if err := cmd.RootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
