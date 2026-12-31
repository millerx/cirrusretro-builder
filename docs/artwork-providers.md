# Artwork provider assessment · Builder 0.6.1

Reviewed 2026-12-31. Prefer **Libretro Thumbnails for offline filename matching**. No real provider is approved for automatic retrieval. Exclude Zophar from automated providers, including fallback. Existing offline-only v3 references remain valid metadata. No change to the [v3 specification](cirruspack-v3.md), artwork credits, security rules or [Player cache plan](artwork-player.md).

## Retrieval and caching

[Libretro’s guide](https://docs.libretro.com/guides/roms-playlists-thumbnails/#thumbnails) describes individual, playlist and on-demand downloads in RetroArch. The [thumbnail repository](https://github.com/libretro-thumbnails/libretro-thumbnails) describes local installation, naming rules and synchronization to the [server](https://thumbnails.libretro.com/). The [organization](https://github.com/libretro-thumbnails/) maintains separate console repositories. These materials document working software and a publicly accessible service.

We found no published grant covering direct requests from an independent private iPhone client, 30-day caching, continued offline use after expiry, redistribution of the mappings or reuse of the underlying commercial covers. This is an unresolved permission question. Neither RetroArch's behavior nor the [separate database license](https://github.com/libretro/libretro-database/blob/master/LICENSE) settles it. Credit Libretro Thumbnails as the index source, retain applicable artwork credits and confirm any additional display or attribution requirements. Keep all reports and indexes private.

Before enabling a live provider, obtain confirmation of permitted third-party use, identification and rate limits, local storage for 30 days, stale retention, conditional refresh and required credits. Verify the rights to display and cache the underlying covers separately. A client must honor stricter provider and HTTP cache requirements. Incompatible terms mean no integration under this plan. No provider contact or account creation is part of this assessment.

[ScreenScraper WebAPI v2](https://www.screenscraper.fr/webapi2.php) explicitly supports developer applications and media lookups. Its eligibility clause covers entirely free, distributed applications. For a private Player, seek prior approval and applicable conditions, including caching and credits. Developers must present their software to receive credentials, enforce server quotas and observe concurrency allowances. The API examples pass developer credentials in requests. Never place them in a public client, repository, logs, artwork URL or package. A music digest is not a ROM identifier. A title search would still need release reconciliation. No developer enrollment, paid tier, backend or API calls were used. This option requires further permission and a secure credential design.

## Measure coverage locally

Save a single **HTML directory listing** for each console from the following indexes, subject to current terms. No recursion, image requests, per-title probes, repository clones or bulk downloads. Record the retrieval date. The links below are provenance for the analysis, never a Player allowlist.

| Console | Named_Boxarts index | Filename count on 2026-12-31 |
| --- | --- | ---: |
| NES | [Nintendo Entertainment System](https://thumbnails.libretro.com/Nintendo%20-%20Nintendo%20Entertainment%20System/Named_Boxarts/) | 10,871 |
| SNES | [Super Nintendo Entertainment System](https://thumbnails.libretro.com/Nintendo%20-%20Super%20Nintendo%20Entertainment%20System/Named_Boxarts/) | 3,964 |
| Genesis | [Mega Drive / Genesis](https://thumbnails.libretro.com/Sega%20-%20Mega%20Drive%20-%20Genesis/Named_Boxarts/) | 3,303 |

Use the validated v2 or v3 package and the existing content-addressed [NES No-Intro cache](providers.md). The command reads local files only. Keep outputs outside the checkout. On POSIX, use a private directory and owner-only permissions.

```sh
umask 077
cirrus match-boxart --as-of 2026-12-31 --no-intro "$snapshot" \
  "$nes_pack" "$private_dir/nes.html" > "$private_dir/nes.json"
cirrus match-boxart --as-of 2026-12-31 \
  "$snes_pack" "$private_dir/snes.html" > "$private_dir/snes.json"
cirrus match-boxart --as-of 2026-12-31 \
  "$genesis_pack" "$private_dir/genesis.html" > "$private_dir/genesis.json"
```

The JSON report records the index URL, retrieval date and SHA-256, collection ID and revision, and one result per stable game ID in manifest order. For NES it also records No-Intro source, [terms](https://datomatic.no-intro.org/terms.html), snapshot date, DAT digest and matched release keys. Supply optional confirmed regional names using the same `--aliases` CSV as [build-v3](generation.md#build-an-artwork-revision-with-builder-061). Alias evidence is hashed. No database edits or changes to collection state occur.

1. Require a complete console-specific server listing, up to 8 MiB, 50,000 entries and 255 UTF-8 bytes per filename. Read href values, since visible names can be truncated. Decode a single path segment once for local comparison. Reject duplicate names, traversal, malformed escapes, double encoding, controls, foreign paths and unexpected structure. A changed index format requires review.
2. For NES use full No-Intro release names with Libretro's documented reserved-character substitutions and the .png suffix. Require the exact indexed filename. For SNES and Genesis only, parse regional naming evidence from the listings directly. On those consoles, check underscore-bearing index titles separately against substituted game and alias names. A substituted ampersand must not be confused with an ordinary space in a literal filename. The NES DAT is never applied to another console.
3. Match whole normalized titles and supplied aliases. Fold case, spacing, article order and punctuation, expand ampersands and degree symbols, and retain numbers, plus and dollar signs and qualifier words. No substring or fuzzy matching. Use US including shared US releases before World for US, unknown and World games. Other known game regions require their matching territory. Never infer a game's release or a music rip's territory from the artwork.
4. Prefer standard releases and simple unlicensed editions, with a unique simple revision as fallback when no primary record exists. Withhold ambiguous normalized identities, conflicting editions, filename substitution collisions and unconfirmed variants. Match counts describe filename evidence. Original game licensing and release eligibility are unchanged.

Report statuses are matched, ambiguous, review and unmatched. Only matched rows carry filenames. A name proves neither image content nor availability, size after decode, region of the depicted box or permission. The report cannot be passed to build-v3 as a mapping. In particular, Libretro filenames contain spaces and punctuation outside v3's existing cover grammar. Never invent alternate filenames, relax escaping, enable a new origin or route through the synthetic test prefix. Any future live integration requires a reviewed encoding and compatibility plan after clearance.
