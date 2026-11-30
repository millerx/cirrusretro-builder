package inventory

import (
	"fmt"
	"io"

	"github.com/millerx/cirrusretro-builder/internal/music"
	"github.com/millerx/cirrusretro-builder/internal/pack"
)

type Capacity struct {
	UniquePayloads       int   `json:"unique_payloads"`
	PayloadBytes         int64 `json:"payload_bytes"`
	NativeSubsongs       int64 `json:"native_subsongs"`
	MinimumPacks         int64 `json:"minimum_packs_by_bytes_and_entries"`
	EstimatedPacks       int   `json:"estimated_packs_with_reserved_overhead"`
	PayloadsPerPackLimit int   `json:"payloads_per_pack_limit"`
	PayloadBytesLimit    int   `json:"bytes_per_payload_limit"`
	ArchiveBytesLimit    int   `json:"bytes_per_archive_limit"`
	ManifestBytesLimit   int   `json:"bytes_per_manifest_limit"`
	ZipBytesReserved     int   `json:"zip_bytes_reserved_per_archive"`
	batchFiles           int
	batchBytes           int64
}

func newCapacity() Capacity {
	// Classic stored ZIP records emitted by Builder need two copies of each
	// member name, fixed local/central headers and an end record. A longest
	// v1 music name is 74 bytes. Reserve a full set and room for descriptors.
	const zipReserve = 22 + (pack.MaxPayloads+1)*(30+46+2*74+16)
	return Capacity{
		PayloadsPerPackLimit: pack.MaxPayloads, PayloadBytesLimit: music.MaxBytes,
		ArchiveBytesLimit: pack.MaxArchiveBytes, ManifestBytesLimit: pack.MaxManifestBytes,
		ZipBytesReserved: zipReserve,
	}
}

func (c *Capacity) add(size int64, tracks int) {
	payloadBudget := int64(c.ArchiveBytesLimit - c.ManifestBytesLimit - c.ZipBytesReserved)
	if c.batchFiles == 0 || c.batchFiles == c.PayloadsPerPackLimit || c.batchBytes+size > payloadBudget {
		c.EstimatedPacks++
		c.batchFiles, c.batchBytes = 0, 0
	}
	c.batchFiles++
	c.batchBytes += size
	c.UniquePayloads++
	c.PayloadBytes += size
	c.NativeSubsongs += int64(tracks)
}

func (c *Capacity) finish() {
	if c.UniquePayloads != 0 {
		c.MinimumPacks = max(
			1+int64(c.UniquePayloads-1)/int64(c.PayloadsPerPackLimit),
			1+(c.PayloadBytes-1)/int64(c.ArchiveBytesLimit),
		)
	}
}

func (s Summary) WriteText(w io.Writer) error {
	nsf, nsfe := s.Formats["nsf"], s.Formats["nsfe"]
	_, err := fmt.Fprintf(w,
		"%d regular files, %d bytes. NSF %d (%d bytes), NSFe %d (%d bytes), other %d.\n"+
			"%d inspected, %d unsupported, %d malformed, %d skipped entries. %d reported native subsongs.\n"+
			"%d exact duplicates, %d cross-format program groups. %d files with missing metadata, %d with ambiguous text.\n"+
			"v1 estimate for %d unique inspected NSF payloads (%d bytes, %d native subsongs) is %d pack(s) with reserved overhead, minimum %d by bytes and entries.\n",
		s.RegularFiles, s.SourceBytes, nsf.Files, nsf.Bytes, nsfe.Files, nsfe.Bytes, s.RegularFiles-nsf.Files-nsfe.Files,
		s.Statuses["inspected"], s.Statuses["unsupported"], s.Statuses["malformed"], s.Statuses["skipped"], s.NativeSubsongs,
		s.ExactDuplicates, s.CrossFormatProgramGroups, s.FilesMissingMetadata, s.FilesWithAmbiguousText,
		s.V1.UniquePayloads, s.V1.PayloadBytes, s.V1.NativeSubsongs, s.V1.EstimatedPacks, s.V1.MinimumPacks)
	return err
}
