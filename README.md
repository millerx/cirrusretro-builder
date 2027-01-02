# Cirrus Retro Builder

Cross-platform **Go** CLI for curating and packaging game music collections for [Cirrus Retro on iPhone](https://github.com/millerx/cirrusretro-ios).

The Builder produces versioned `.cirruspack` archives (ZIP + JSON + native music files); the Player independently imports and plays them. Builder 0.6.1 adds optional offline console photographs, credits and game cover references. See the [v3 contract](docs/cirruspack-v3.md), [JSON Schema](schema/manifest-v3.json), [resource notices](resources/artwork/ATTRIBUTION.md), [generation guide](docs/generation.md#build-an-artwork-revision-with-builder-061) and [Player handoff](docs/artwork-player.md). The Builder works offline. For one private US Player, owner-supplied NES mappings support Zophar on explicit track-list open. Historical offline bindings stay offline. Libretro remains a separate profile. Use [match-boxart](docs/artwork-providers.md) to measure Libretro filename coverage from local indexes and NES No-Intro metadata.

Builder 0.5.3 introduced single-console personal collections with native NSF and NSFe. See the [v2 contract](docs/cirruspack-v2.md), [schema](schema/manifest-v2.json), and [generation and Player handoff](docs/b6c-handoff.md). The [v1 contract](docs/cirruspack-v1.md) and [JSON Schema](schema/manifest-v1.json) define the interchange format introduced in Builder 0.1.0.

## Project steering

- [Engineering and review policy](AGENTS.md)
- [Roadmap and milestones](ROADMAP.md)
- [Deferred work and architecture questions](BACKLOG.md)

## Data and licensing

Only synthetic or explicitly redistributable fixture music belongs in this public repository. Keep copyrighted music, ROMs, artwork without distribution rights, personal catalogs and generated private packs outside Git. Use lawfully supplied music or an explicit, rights-cleared acquisition configuration.

## Build and verify 0.6.1

From the repository root with Go 1.26 or later:

```sh
go test ./...
go build -o cirrus ./cmd/cirrus
./cirrus version
./cirrus validate examples/multi-nsf.cirruspack
./cirrus inspect examples/single-vgm.cirruspack
./cirrus validate-update examples/multi-nsf.cirruspack examples/nes-v2.cirruspack
./cirrus inspect --playlists examples/nes-v2.cirruspack
./cirrus validate-update examples/nes-v2.cirruspack examples/nes-v3.cirruspack
./cirrus inspect examples/nes-v3.cirruspack
```

Validation exits successfully only after checking the archive, metadata, payloads and track mappings. Inspection prints the validated manifest as JSON. Both commands report failures on stderr and exit with status 1. Invalid command syntax exits with status 2.

To reproduce the public reference packs, run `python3 examples/generate.py` and `git diff --exit-code -- examples/`. Python is needed only for fixture regeneration. CI runs Go tests, vet, fixture reproduction and cross-compiles the CLI for Linux, macOS and Windows. Builder agents may merge eligible PRs under the quality gates in AGENTS.md; the iPhone Player follows its separate protected TestFlight and owner acceptance policy.

## Acquire approved downloads

Run `cirrus acquire --dry-run CONFIG WORKSPACE` to validate the plan first. See the [acquisition guide](docs/acquisition.md) and [B6B pilot results](docs/b6b-pilot.md).

## Inventory NES sources and estimate capacity

Run `cirrus inventory DIRECTORY` on local NSF and NSFe sources. It emits JSON Lines to stdout and a concise summary to stderr. Review the [inventory guide](docs/source-inventory.md) for the private workspace, metadata and playlist fields, duplicate detection and v1 capacity estimates.

## Scan a private source directory

Run `cirrus scan DIRECTORY` to write one JSON object per non-directory entry to stdout in lexical walk order. Save reports outside the input tree and source control. Each record gives the relative source path, status and detected format when recognized. The scanner reads signatures regardless of filename and shares the package validator's NSF, SPC and raw VGM profiles. It skips links and special entries and reports unrecognized, malformed, oversized and unsupported inputs. Gzip signatures include possible VGZ files and are never decompressed. Read or output failures exit 1 and leave an incomplete stream.

For a supported file, `sha256` covers every source byte, including tags. Select a native track by this digest and a one-based index from 1 through `track_count`. NSF also reports the starting subsong. Byte-identical files point to the first path in `duplicate_of`. These selectors identify exact inputs for curation. A retagged file has a new digest.

NSF reports header game, artist and copyright. Tagged SPC reports common ID666 fields and the artist for recognizable text dates. Ambiguous binary/text fields are preserved in the raw ID666 tail. VGM reports the PSG clock and the header's declared sample count. Display tags trim padding and replace invalid UTF-8. Base64 `raw_tags` preserve original fixed-width bytes. The `missing` list names game, track and artist fields without extracted text. Release region, rights, per-subsong titles and playback duration require separate evidence.

See the [metadata provider guide](docs/providers.md) for opt-in NES DAT and curator CSV imports, source assessments, cached provenance and synthetic examples.

The [private curation guide](docs/curation.md) covers SQLite catalog sync, regional matching, ambiguity, manual choices, track titles and explicit source revisions.

The [package generation guide](docs/generation.md) covers private NES-US builds, authored v1 manifests, deterministic output, inspection, revision comparison and incremental validation.
