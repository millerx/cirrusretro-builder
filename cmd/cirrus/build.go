package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/millerx/cirrusretro-builder/internal/catalog"
	"github.com/millerx/cirrusretro-builder/internal/collection"
	"github.com/millerx/cirrusretro-builder/internal/pack"
)

const buildUsage = "cirrus build DB DIR COLLECTION_ID REVISION OUTPUT | pack MANIFEST DIR OUTPUT | {compare|validate-update} OLD NEW"

func buildCommand(args []string) error {
	switch args[0] {
	case "build":
		if len(args) != 6 {
			return flag.ErrHelp
		}
		rev, err := strconv.Atoi(args[4])
		if err != nil {
			return err
		}
		db, err := catalog.Open(args[1], false)
		if err != nil {
			return err
		}
		defer db.Close()
		r, err := catalog.View(db)
		if err != nil {
			return err
		}
		s, err := collection.Build(r, args[2], args[3], rev, args[5])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(s)
	case "pack":
		if len(args) != 4 {
			return flag.ErrHelp
		}
		m, err := pack.ReadManifest(args[1])
		if err != nil {
			return err
		}
		return pack.Generate(*m, args[2], args[3], nil)
	default:
		if len(args) != 3 {
			return flag.ErrHelp
		}
		diff, err := pack.Compare(args[1], args[2])
		if err != nil {
			return err
		}
		if args[0] == "validate-update" {
			if err := diff.ValidateUpdate(); err != nil {
				return err
			}
			_, err = fmt.Printf("valid: %s revision %d to %d\n", diff.Collection, diff.OldRevision, diff.NewRevision)
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(diff)
	}
}
