package main

import (
	"encoding/json"
	"io"

	"github.com/millerx/cirrusretro-builder/internal/inventory"
)

func inventoryCommand(dir string, out, summary io.Writer) error {
	enc := json.NewEncoder(out)
	s, err := inventory.Walk(dir, func(r inventory.File) error { return enc.Encode(r) })
	if err != nil {
		return err
	}
	if err := enc.Encode(s); err != nil {
		return err
	}
	return s.WriteText(summary)
}
