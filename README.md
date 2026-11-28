# Cirrus Retro Builder

Cross-platform **Go** CLI for curating and packaging game music collections for [Cirrus Retro on iPhone](https://github.com/millerx/cirrusretro-ios).

The Builder produces versioned `.cirruspack` archives (ZIP + JSON + native music files); the Player independently imports and plays them. The [v1 contract](docs/cirruspack-v1.md) and [JSON Schema](schema/manifest-v1.json) define the interchange format for Builder 0.1.0.

## Project steering

- [Engineering and review policy](AGENTS.md)
- [Roadmap and milestones](ROADMAP.md)
- [Deferred work and architecture questions](BACKLOG.md)

## Data and licensing

Only synthetic or explicitly redistributable fixture music belongs in this public repository. Keep copyrighted music, ROMs, artwork without distribution rights, personal catalogs and generated private packs outside Git. The Builder will work with music files supplied lawfully by the owner, not acquire copyrighted game content automatically.

## Build and verify 0.1.0

From the repository root with Go 1.26 or later:

```sh
go test ./...
go build -o cirrus ./cmd/cirrus
./cirrus version
./cirrus validate examples/multi-nsf.cirruspack
./cirrus inspect examples/single-vgm.cirruspack
```

Validation exits successfully only after checking the archive, metadata, payloads and track mappings. Inspection prints the validated manifest as JSON. Both commands report failures on stderr and exit with status 1. Invalid command syntax exits with status 2.

To reproduce the two public reference packs, run `python3 examples/generate.py` and `git diff --exit-code -- examples/`. Python is needed only for fixture regeneration. CI runs Go tests, vet, fixture reproduction and cross-compiles the CLI for Linux, macOS and Windows. Builder agents may merge eligible PRs under the quality gates in AGENTS.md; the iPhone Player retains its manual merge policy.
