package main

import (
	"fmt"
	"os"

	"github.com/sikvel71rus/meeting-helper/internal/cli"
	"github.com/sikvel71rus/meeting-helper/internal/config"
	"github.com/sikvel71rus/meeting-helper/internal/logger"
)

func main() {
	cfg, args, err := config.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := logger.Initialize(cfg.LogLevel); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	root := cli.NewRoot(cfg)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, cli.UserMessage(err))
		os.Exit(cli.ExitCode(err))
	}
}
