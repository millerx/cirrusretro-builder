package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/millerx/cirrusretro-builder/internal/artwork"
	"github.com/millerx/cirrusretro-builder/internal/catalog"
	"github.com/millerx/cirrusretro-builder/internal/collection"
	"github.com/millerx/cirrusretro-builder/internal/pack"
	"github.com/millerx/cirrusretro-builder/internal/provider"
)

const buildUsage = "cirrus build DB DIR COLLECTION_ID REVISION OUTPUT | build-v2 [--source TEXT --rights TEXT] [--previous PACK] DB DIR COLLECTION_ID REVISION OUTPUT | build-v3 [--resources DIR] [--aliases FILE] [--overrides FILE] [--libretro-index HTML --as-of DATE [--no-intro SNAPSHOT] | --mapping FILE [--track-open]] OLD NEW | match-boxart --as-of DATE [--no-intro SNAPSHOT] [--aliases CSV] PACK INDEX_HTML | pack [--previous PACK] MANIFEST DIR OUTPUT | {compare|validate-update} OLD NEW"

func buildCommand(args []string) error {
	switch args[0] {
	case "match-boxart":
		opts := flag.NewFlagSet(args[0], flag.ContinueOnError)
		date := opts.String("as-of", "", "index retrieval date (YYYY-MM-DD)")
		snapshot := opts.String("no-intro", "", "content-addressed NES No-Intro snapshot")
		aliases := opts.String("aliases", "", "private, confirmed alternate titles")
		if err := opts.Parse(args[1:]); err != nil {
			return err
		}
		if opts.NArg() != 2 || *date == "" {
			return flag.ErrHelp
		}
		var dat *provider.Snapshot
		if *snapshot != "" {
			var err error
			dat, err = catalog.ReadSnapshot(*snapshot)
			if err != nil {
				return err
			}
		}
		report, err := artwork.MatchBoxart(opts.Arg(0), opts.Arg(1), *date, *aliases, dat)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(report)
	case "build-v3":
		opts := flag.NewFlagSet("build-v3", flag.ContinueOnError)
		var o artwork.Options
		opts.StringVar(&o.LibretroIndex, "libretro-index", "", "local Named_Boxarts index")
		opts.StringVar(&o.AsOf, "as-of", "", "index retrieval date (YYYY-MM-DD)")
		snapshot := opts.String("no-intro", "", "content-addressed NES No-Intro snapshot")
		opts.StringVar(&o.Resources, "resources", "resources/artwork", "artwork resource root")
		opts.BoolVar(&o.TrackOpen, "track-open", false, "enable track-open references from a private NES Zophar path mapping")
		opts.StringVar(&o.Mapping, "mapping", "", "local mapping with HTTPS prefix")
		opts.StringVar(&o.Aliases, "aliases", "", "regional alias CSV")
		opts.StringVar(&o.Overrides, "overrides", "", "curated cover CSV")
		if err := opts.Parse(args[1:]); err != nil {
			return err
		}
		if opts.NArg() != 2 {
			return flag.ErrHelp
		}
		if *snapshot != "" {
			var err error
			o.NoIntro, err = catalog.ReadSnapshot(*snapshot)
			if err != nil {
				return err
			}
		}
		r, err := artwork.Build(opts.Arg(0), opts.Arg(1), o)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(r)
	case "build-v2":
		opts := flag.NewFlagSet("build-v2", flag.ContinueOnError)
		source := opts.String("source", "", "default source credit for uncredited items")
		rights := opts.String("rights", "", "documented usage basis for uncredited items")
		prev := opts.String("previous", "", "prior revision to validate before publication")
		if err := opts.Parse(args[1:]); err != nil {
			return err
		}
		a := opts.Args()
		if len(a) != 5 {
			return flag.ErrHelp
		}
		rev, err := strconv.Atoi(a[3])
		if err != nil {
			return err
		}
		db, err := catalog.Open(a[0], false)
		if err != nil {
			return err
		}
		defer db.Close()
		r, err := catalog.View(db)
		if err != nil {
			return err
		}
		report, buildErr := collection.PersonalNES(r, a[1], a[2], rev, a[4], *source, *rights, *prev)
		if err = json.NewEncoder(os.Stdout).Encode(report); err != nil {
			return err
		}
		return buildErr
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
		opts := flag.NewFlagSet("pack", flag.ContinueOnError)
		prev := opts.String("previous", "", "prior revision")
		if err := opts.Parse(args[1:]); err != nil {
			return err
		}
		args = opts.Args()
		if len(args) != 3 {
			return flag.ErrHelp
		}
		m, err := pack.ReadManifest(args[0])
		if err != nil {
			return err
		}
		return pack.GenerateRevision(*m, args[1], args[2], nil, *prev)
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
