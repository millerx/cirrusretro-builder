package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/millerx/cirrusretro-builder/internal/pack"
	"github.com/millerx/cirrusretro-builder/internal/scan"
)

func main() {
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "version" {
		fmt.Println("0.6.1")
		return
	}
	if len(args) > 0 && args[0] == "acquire" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		err := acquireCommand(ctx, args[1:], os.Stdout)
		stop()
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stderr, "usage:", acquisitionUsage)
			os.Exit(2)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(args) > 0 {
		switch args[0] {
		case "build", "build-v2", "build-v3", "match-boxart", "pack", "compare", "validate-update":
			if err := buildCommand(args); err != nil {
				if err == flag.ErrHelp {
					fmt.Fprintln(os.Stderr, "usage:", buildUsage)
					os.Exit(2)
				}
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	if len(args) > 0 && args[0] == "catalog" {
		if err := catalogCommand(args[1:]); err != nil {
			if err == flag.ErrHelp {
				fmt.Fprintln(os.Stderr, "usage:", catalogUsage)
				os.Exit(2)
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(args) > 0 && args[0] == "provider" {
		if err := importProvider(args[1:]); err != nil {
			if err == flag.ErrHelp {
				fmt.Fprintln(os.Stderr, "usage:", providerUsage)
				os.Exit(2)
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(args) == 2 && args[0] == "inventory" && args[1] != "-h" && args[1] != "--help" {
		if err := inventoryCommand(args[1], os.Stdout, os.Stderr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(args) == 2 && args[0] == "scan" {
		enc := json.NewEncoder(os.Stdout)
		if err := scan.Walk(args[1], func(r scan.Record) error { return enc.Encode(r) }); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(args) == 3 && args[0] == "inspect" && args[1] == "--playlists" {
		order, err := pack.ListeningOrder(args[2])
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(order)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(args) != 2 || (args[0] != "validate" && args[0] != "inspect") {
		fmt.Fprintln(os.Stderr, "usage: cirrus version | scan DIRECTORY | inventory DIRECTORY | acquire ... | provider ... | catalog ... | build ... | build-v2 ... | build-v3 ... | match-boxart ... | pack ... | {compare|validate-update} OLD NEW | {validate|inspect} PACK")
		os.Exit(2)
	}
	m, err := pack.Read(args[1])
	if err == nil {
		if args[0] == "inspect" {
			encoder := json.NewEncoder(os.Stdout)
			encoder.SetIndent("", "  ")
			err = encoder.Encode(m)
		} else {
			fmt.Printf("valid: %s revision %d\n", m.Collection, m.Revision)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
