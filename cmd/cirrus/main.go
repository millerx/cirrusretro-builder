package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/millerx/cirrusretro-builder/internal/pack"
	"github.com/millerx/cirrusretro-builder/internal/scan"
)

func main() {
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "version" {
		fmt.Println("0.2.0")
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
	if len(args) != 2 || (args[0] != "validate" && args[0] != "inspect") {
		fmt.Fprintln(os.Stderr, "usage: cirrus version | scan DIRECTORY | {validate|inspect} PACK")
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
