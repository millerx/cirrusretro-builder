package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/millerx/cirrusretro-builder/internal/acquire"
)

const acquisitionUsage = "cirrus acquire [--dry-run] CONFIG WORKSPACE"

func acquireCommand(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("acquire", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dryRun := flags.Bool("dry-run", false, "validate and print the plan without making changes")
	if err := flags.Parse(args); err != nil || flags.NArg() != 2 {
		return flag.ErrHelp
	}
	config, err := acquire.ReadConfig(flags.Arg(0))
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	if *dryRun {
		return enc.Encode(config)
	}
	return acquire.Run(ctx, config, flags.Arg(1), func(receipt acquire.Receipt) error {
		if err := enc.Encode(receipt); err != nil {
			return fmt.Errorf("write acquisition result: %w", err)
		}
		return nil
	})
}
