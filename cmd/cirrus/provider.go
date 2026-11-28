package main

import (
	"flag"
	"fmt"

	"github.com/millerx/cirrusretro-builder/internal/provider"
)

const providerUsage = "cirrus provider {no-intro DAT DATE CACHE_DIR | curator CSV DATE CACHE_DIR CREDIT TERMS}"

func importProvider(args []string) error {
	var source, terms string
	switch {
	case len(args) == 4 && args[0] == "no-intro":
	case len(args) == 6 && args[0] == "curator":
		source, terms = args[4], args[5]
	default:
		return flag.ErrHelp
	}
	s, err := provider.Import(args[0], args[1], args[2], source, terms)
	if err != nil {
		return err
	}
	path, err := provider.Cache(args[3], s)
	if err == nil {
		_, err = fmt.Println(path)
	}
	return err
}
