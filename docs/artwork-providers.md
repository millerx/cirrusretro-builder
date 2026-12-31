# Artwork provider assessment · Builder 0.6.1

Reviewed 2026-12-31 for one owner's private, noncommercial iPhone music library in the United States. **Approve Libretro Thumbnails for optional on-demand identification thumbnails under the limits below.** Exclude Zophar from automated requests and fallback. This is a project risk assessment for a particular use. It conveys no provider endorsement, copyright license or assurance for another jurisdiction, commercial service, public gallery or redistributed collection.

## Service access and evidence

| Question | Finding and consequence |
| --- | --- |
| Automated retrieval | [Libretro documents](https://docs.libretro.com/guides/roms-playlists-thumbnails/#thumbnails) individual downloads and fetching thumbnails as entries become visible in RetroArch. No express prohibition of modest individual automated requests or published numeric quota was found in the reviewed materials. Do not crawl, prefetch, bypass denial or retry through another host. |
| Third-party clients | No first-party-only condition, authentication requirement or ban on independent clients was identified for the [public HTTPS service](https://thumbnails.libretro.com/). The [project README](https://github.com/libretro-thumbnails/libretro-thumbnails) describes installation, the index and server synchronization. The guide targets RetroArch. An [independent developer's question](https://github.com/libretro-thumbnails/libretro-thumbnails/issues/173) had no published answer when reviewed. That leaves uncertainty, without establishing either an integration license or a prohibition. |
| Caching | The guide and repository contemplate local copies. No separate published maximum storage period was identified. Respect the actual image response on every retrieval. The 30-day window is a client ceiling. The server can shorten or prohibit storage or reuse. HTTP freshness is distinct from copyright permission. |
| Image rights | No blanket license for the underlying commercial artwork was identified in the [thumbnail organization](https://github.com/libretro-thumbnails/). Do not extend the [separate database license](https://github.com/libretro/libretro-database/blob/master/LICENSE) to publishers' artwork. Use the limited US basis below. Credit the service, retain known creator and rightsholder notices and avoid implying that Libretro owns the images. |

Three public NES index entries were checked with HTTPS HEAD only. Two returned 200, image/png, ETag, Last-Modified and Cache-Control max-age=2678400 (31 days), with nonzero Age. One returned a cached 404 even though listed. No image body was retrieved. These observations apply only to those responses. Directory HTML returned no-cache. Never infer image policy from the listing, hard-code sample values, or assume every mapping works. Follow [HTTP caching rules](https://www.rfc-editor.org/rfc/rfc9111.html#section-4) and the [Player handoff](artwork-player.md). Recheck terms and access behavior before enabling this in a Player release and on policy changes. Stop on a provider objection, removal request or conflicting restriction.

## US private use assessment

Local cache copies implicate the [reproduction right under §106](https://www.law.cornell.edu/uscode/text/17/106) even without public display or distribution. [Section 107](https://www.law.cornell.edu/uscode/text/17/107) can independently permit fair use without individual negotiation. The [Copyright Office](https://www.copyright.gov/fair-use/) explains that the inquiry is fact-specific.

1. **Purpose.** Small visual keys help identify and navigate music already in a personal library. That function and noncommercial context favor fair use. Decorative, promotional or standalone viewing would weaken this rationale.
2. **Nature.** The designs are creative and ordinarily already published. Their creative content weighs against copying.
3. **Amount.** Recognizing a package can require the full front design. Retrieve one bounded thumbnail only when visible, use a reduced display size and keep only a display-sized rendition in the private cache. Discard original response bytes after decoding. No zoom, export, full-size viewer, photo-library saves, backup, sharing or collection of originals.
4. **Market.** Limited, private identification thumbnails are unlikely to substitute for packaging or print-quality reproductions. Licensing markets for digital covers may still be affected, especially at scale. No redistribution, public hosting or bulk access is covered by this decision.

The reduced-image indexing analysis in [Kelly](https://www.copyright.gov/fair-use/summaries/kelly-arriba-9thcir2003.pdf) and [Perfect 10](https://www.copyright.gov/fair-use/summaries/perfect10-amazon-9thcir2007.pdf) supports this analogy. Neither case decides this app's use. The [Supreme Court's Warhol decision](https://www.supremecourt.gov/opinions/22pdf/21-869_87ad.pdf) emphasizes the specific purpose of the challenged use. There is no automatic noncommercial exception or statutory 30-day safe harbor. On balance the narrow identification use has a reasonable fair-use basis with residual uncertainty. Attribution alone does not supply rights. If a provider or title falls outside this basis, use a placeholder or separately authorized material.

## Alternatives

Zophar remains excluded by owner choice. Its [legal notice](https://www.zophar.net/legal.html) does not determine the policy for any other service. Existing offline-only metadata is retained for compatibility. [ScreenScraper WebAPI v2](https://www.screenscraper.fr/webapi2.php) has an explicit eligibility condition for free distributed applications, with prior approval otherwise. It requires developer credentials and client quota enforcement. No integration, credentials, paid account, proxy or automatic fallback is needed here. A valid existing license or applicable authorization is sufficient where it covers the actual service and artwork use.

## Measure coverage locally

Save a single **HTML directory listing** for each console from the following indexes, subject to current terms. No recursion, image requests, per-title probes, repository clones or bulk downloads. Record the retrieval date. The [contract](cirruspack-v3.md) defines the exact Player allowlist. Index listings are Builder inputs only.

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

Report statuses are matched, ambiguous, review and unmatched. Only matched rows carry filenames. A name proves neither image content nor availability, size after decode, region of the depicted box or permission. The private report itself remains offline evidence. [Generate bindings](generation.md#build-an-artwork-revision-with-builder-061) directly from the same index and snapshot. Unsupported filenames remain available for review without blocking the music. Use a private, index-checked override for a confirmed alternate or a blank override for suppression. Do not use live probes as part of matching.
