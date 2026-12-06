package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/millerx/cirrusretro-builder/internal/catalog"
)

const catalogUsage = "cirrus catalog {sync DB DIR [SNAPSHOT...] | report DB | choose DB ITEM GAME | omit DB ITEM | auto DB ITEM | label DB ITEM INDEX TITLE | credit DB ITEM REGION SOURCE RIGHTS | revise DB OLD NEW}"

func catalogCommand(args []string) error {
	if len(args) < 2 {
		return flag.ErrHelp
	}
	op := args[0]
	n := len(args)
	valid := (op == "sync" && n >= 3) || (op == "report" && n == 2) || ((op == "omit" || op == "auto") && n == 3) || ((op == "choose" || op == "revise") && n == 4) || (op == "label" && n == 5) || (op == "credit" && n == 6)
	if !valid {
		return flag.ErrHelp
	}
	db, err := catalog.Open(args[1], op == "sync")
	if err != nil {
		return err
	}
	defer db.Close()
	switch op {
	case "sync":
		return catalog.Sync(db, args[2], args[3:])
	case "report":
		r, err := catalog.View(db)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	id, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil || id < 1 {
		return fmt.Errorf("expected positive item ID")
	}
	switch op {
	case "omit", "auto":
		return catalog.SetOmitted(db, id, op == "omit")
	case "credit":
		return catalog.Credit(db, id, args[3], args[4], args[5])
	case "label":
		idx, err := strconv.Atoi(args[3])
		if err != nil {
			return err
		}
		return catalog.Label(db, id, idx, args[4])
	default:
		other, err := strconv.ParseInt(args[3], 10, 64)
		if err != nil {
			return err
		}
		if op == "choose" {
			return catalog.Choose(db, id, other)
		}
		return catalog.Revise(db, id, other)
	}
}
