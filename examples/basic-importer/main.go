package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	configreader "github.com/ianflanagan1/config-reader"
	"github.com/ianflanagan1/config-reader/examples/basic-importer/config"
)

const appName = "example-cli"

func run(arguments []string, stdout io.Writer) error {
	// Flags
	flagSet := flag.NewFlagSet(appName, flag.ContinueOnError)

	var specifiedConfigPath string
	flagSet.StringVar(&specifiedConfigPath, "config", "", "Path to the TOML configuration file")

	if err := flagSet.Parse(arguments); err != nil {
		return err
	}
	if flagSet.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flagSet.Args())
	}

	// Config
	specifiedConfigPath, err := configreader.ResolvePath(appName, specifiedConfigPath)
	if err != nil {
		return err
	}

	effectiveConfig, err := configreader.Load(specifiedConfigPath, config.Parse)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(
		stdout,
		"Loaded %q: server=%s:%d log-level=%s\n",
		specifiedConfigPath,
		effectiveConfig.Server().Host(),
		effectiveConfig.Server().Port(),
		effectiveConfig.Log().Level(),
	)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "example-cli:", err)
		os.Exit(1)
	}
}
