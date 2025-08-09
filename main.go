package main

import (
	"os"

	"github.com/tae2089/kube-monitoring-ai/cmd"
)

func main() {
	rootCmd := cmd.NewRootCmd()
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
