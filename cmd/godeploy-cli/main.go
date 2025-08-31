package main

import (
	"os"
)

func main() {
	if err := RunCLI(); err != nil {
		os.Exit(1)
	}
}