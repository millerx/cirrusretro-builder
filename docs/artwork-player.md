# Player handoff for artwork

Target a separate Player milestone after [0.5.10 main](https://github.com/millerx/cirrusretro-ios/tree/475cb53a76f1eb594962c5d53fd43fe37f301565). That version rejects v3. Keep the accepted v2 packages installed until support ships. [Contract](cirruspack-v3.md) · [Schema](../schema/manifest-v3.json) · [Attribution](../resources/artwork/ATTRIBUTION.md)

## Import and upgrade

1. Extend StoredArchive outer preflight for 2,050 entries and the two literal image paths and size limits. Reapply v1/v2 tighter rules after version dispatch. In PackManifest and ManifestGrammar add the closed nested objects only to v3, including when schema_version appears last. Enforce byte-exact URL validation, inventory, CRC, digest and full image checks offline. Bound scratch space, discard ancillary profiles before platform decoding and downsample separately for display. One RGBA surface alone may need 68,000,000 bytes. Profile peak RSS with the originals.
2. Audit equality checks for version 2 in PackManifest, PackV2, LibraryCatalog, PlayerModel and CirrusRetro. Dispatch supported v2 and v3 through identical native validation, program signatures, timing, Music and Everything sequences, repeated and omitted subsongs and sound effects. Keep the 0.5.10 soundtrack-scoped transport. Do not restore custom queues.
3. In CollectionStore account for snapshot, disk reserve, image bytes and block rounding. Stage verified image bytes separately from audio and its metadata shards in the immutable generation. Preserve manifest credits. Keep cancellation and atomic pointer replacement, old-layout relaunch, retired-ID checks and same-revision repair including image integrity. Keep recording IDs, favorites, preferences and sequence selection across upgrade. Missing artwork after install never blocks library load, indexing or playback.
4. Provide an accessible, offline credits view reachable from the relevant collection or game. Show the title, author, source, selected license and URI, modifications, provider and rights where present. Support VoiceOver, Dynamic Type and meaningful labels. Keep license notices selectable. No automatic navigation, markup, implied endorsement or substitution of game licensing for image rights.

## On-demand behavior and limits

Current real references are **offline-only**. Exclude Zophar from all automated retrieval and fallback. [Libretro index reports and ScreenScraper assessment](artwork-providers.md) authorize no runtime providers. Show placeholders and issue no requests, including DNS, even if a cached URL or edited metadata suggests otherwise. Exercise the following behavior with the test-only mock transport. Enabling a real origin later requires rights clearance for automated access, caching including stale retention, attribution and use, plus an explicit contract and application policy update.

- For an approved visible game, resolve only the validated reference and load asynchronously off the audio and UI threads. No mapping means a placeholder without a request. No bulk prefetch, backend, credentials, accounts, analytics or telemetry. No network dependency for music, launch or installation.
- Use a local bounded cache keyed by the complete validated URL and provider policy. Deduplicate concurrent loads for the same key. Cancel obsolete observers and prevent late results from updating reused cells. Never use a supplied filename as a cache path. On collection update or removal retire obsolete bindings.
- Timestamp successful validation at retrieval. Reuse without requests for 30 × 86,400 seconds. At expiry refresh on next demand. Keep the previous verified entry usable offline or on failure, without extending its freshness. Replace atomically only after validation. Treat clock rollback as stale. Evict least recently used entries above 128 MiB on disk or 32 MiB decoded memory. Exclude the disk cache from backup.
- Allow at most three simultaneous downloads and one decode. Limit a response to 4 MiB streamed even without Content-Length. Reject content encodings other than identity. Require HTTP 200, matching JPEG/PNG MIME, extension and actual static format, maximum 3,072 on either axis and 8,000,000 pixels before allocation. Bound requests to 15 seconds. Retry transient failures once after at least two seconds while still needed. Then suppress new attempts for 15 minutes, respecting longer Retry-After. No immediate retries for permanent errors. No background retry loop.
- Use HTTPS on port 443, normal certificate and hostname verification, no redirects, cookies, authentication or referrer. Independently allowlist the exact origin and path. Before each connection validate every DNS answer and the connected peer as globally routable unicast. Reject private, loopback, link-local, mapped local IPv4, multicast, special-use and reserved addresses, rebinding and mixed answers. Bind the connection to validated addresses while retaining TLS hostname verification. Fail closed if the transport cannot enforce this.

## Interoperability tests

Rebuild with `python3 examples/generate.py`. The PNG and all music are original CC0 studies. The mock can serve the checkerboard as study.png. Never contact a live server for tests.

| Fixture | SHA-256 | Result |
| --- | --- | --- |
| nes-v3.cirruspack | `70a5274b5af8a120ce81ed9699648d74b940f73ce223479f1a908e3aa8eaeff6` | Upgrade nes-v2 to revision 3, show offline checkerboard and credits, retain all 16 rows and identical Music order. |
| plain-v3.cirruspack | `46fd849d6581f381a019f80d9291f54c99940a884e0572464b768a6c209e9385` | Alternate upgrade without art. Reject as conflicting after nes-v3. |
| invalid-url-v3.cirruspack | `616b3dd59853fea5ef336e8c1cae8b84a9f38042a044f67f1a35739e50f97d9b` | Reject escaped traversal before publication. |
| invalid-dimensions-v3.cirruspack | `4756b071d8fa6b3ca412de405c10cb00921be688123b722f2d7ba6298c3a0e57` | Valid checksum, reject width 6,001 before decode. |

Test bad hashes and CRCs, orphan members, symlinks, duplicate keys, APNG, progressive JPEG, truncated images, dimension overflow, unsafe references, redirects and blocked destinations. Use a fake clock and transport for day 30, refresh failure, stale offline access, deduplication, retry ceilings, cache eviction, cancellation and zero traffic under offline-only policy. Exercise v1 and v2 regressions, identical reimport, retired IDs, downgrade, same-revision conflict, interrupted upgrade, disk pressure and relaunch.

After a compatible Player build, the owner can test each private revision 2 in place after backing up revision 1. Check console photos, credits, placeholders, favorites, Music and Everything order and offline playback across relaunch. Record device, OS, build, memory and responsiveness. Keep rollback archives. An older revision cannot be installed over a newer one as an ordinary update. No physical verification is part of Builder delivery.
