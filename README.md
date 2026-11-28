# Cirrus Retro Builder

Cross-platform **Go** CLI for curating and packaging game music collections for [Cirrus Retro on iPhone](https://github.com/millerx/cirrusretro-ios).

The Builder produces versioned `.cirruspack` archives (proposed ZIP + JSON + native music files); the Player independently imports and plays them. The package contract will be specified and tested in **B1 / 0.1.0** before adding real metadata providers or changing the Player.

## Project steering

- [Engineering and review policy](AGENTS.md)
- [Roadmap and milestones](ROADMAP.md)
- [Deferred work and architecture questions](BACKLOG.md)

## Data and licensing

Only synthetic or explicitly redistributable fixture music belongs in this public repository. Keep copyrighted music, ROMs, artwork without distribution rights, personal catalogs and generated private packs outside Git. The Builder will work with music files supplied lawfully by the owner, not acquire copyrighted game content automatically.

## Current status

B1 is planned; no CLI or package spec has been implemented yet. See [ROADMAP.md](ROADMAP.md) for acceptance criteria. The owner alone performs GitHub PR merges.
