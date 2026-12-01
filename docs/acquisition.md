# Acquire approved NES music

Use `cirrus acquire` for an explicit, local list of individual publisher-approved downloads. The command handles raw NSF and NSFe files and selected music members of a classic ZIP. It creates no provider catalog or collection. Use [inventory](source-inventory.md) and [curation](curation.md) separately.

Use the established private workspace or an existing private directory on a filesystem that supports hard links and directory rename. Store the configuration outside Git. Check the payload's usage basis and the provider's allowed download mechanism before adding it. If the publisher supplies no checksum, pin the SHA-256 of a copy you obtained and verified through that same permitted route. Avoid expiring or credential-bearing URLs. The configuration, command results and provenance receipts contain source URLs and rights statements.

```sh
cirrus acquire --dry-run /private/source.json /private/nes-us
cirrus acquire /private/source.json /private/nes-us
cirrus inventory /private/nes-us/sources
```

Dry run validates and prints the configuration without contacting the provider or touching the workspace. A source config has this shape. The host and digest below are illustrative.

```json
{
  "version": 1,
  "source": "example-artist",
  "assets": [
    {
      "url": "https://example.test/approved-album.zip",
      "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "members": ["album/Original Work.nsfe"],
      "attribution": "Example Artist, Original Work",
      "usage_basis": "Example Artist's license permits private analysis",
      "rights_url": "https://example.test/license",
      "access_basis": "Publisher provides this direct download for individual retrieval",
      "access_url": "https://example.test/album",
      "verified_on": "2026-11-30"
    }
  ]
}
```

For a direct NSF or NSFe asset, replace `members` with `name` and supply a single filename. ZIP member names are exact, case-sensitive, and use portable ASCII paths. Nonselected members stay in the intact, pinned archive. Keep any original license or credit notices required for the intended use. The command records evidence supplied by the curator. Verify rights and the access mechanism against the linked sources.

Each successful asset prints one JSON Line. Exact object bytes are cached by SHA-256 in `archives/acquisition/`. The tool rechecks those bytes on retry. Provenance records include the configured evidence, original member name, payload digest and extracted byte size. Receipts live in `provenance/acquisition/SOURCE/`. Verified sources appear in `sources/SOURCE/ASSET_SHA256/` after the whole asset has been staged. An interrupted batch can resume with the same command. Retrying a failed transfer starts the affected object again. A conflict with existing bytes or provenance stops for review. Use a new source name for deliberately distinct provenance.

Run one acquisition at a time per provider. The command starts at most one HTTP request per second, in series, with a 90-second timeout per request. It uses explicit HTTPS URLs, refuses redirects, stops on HTTP errors, and leaves authentication, interactive downloads and provider consent to the documented provider workflow. There are no automated source discovery or bulk archive recipes.

Each invocation accepts up to 64 objects, 128 MiB of network content and 256 MiB of selected output. Limits are 32 MiB per ZIP, 256 ZIP entries, 512 KiB of central directory, 64 MiB in declared expanded entries per ZIP, 200:1 expansion per file and 8 MiB per music payload. The ZIP reader checks portable paths, collisions, entry types, declared sizes and the integrity of selected entries. Extraction verifies the NSF or NSFe signature. The inventory performs structural inspection before curation. The original payload is retained byte for byte.
