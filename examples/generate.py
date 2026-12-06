"""Build the original CC0 synthetic reference archives with Python 3."""
import hashlib
import json
from pathlib import Path
import struct
from zipfile import ZipFile, ZipInfo


def nsf():
    # Two silent subsongs. Both init and play point at the same RTS.
    data = bytearray(129)
    data[:8] = b"NESM\x1a\x01\x02\x01"
    struct.pack_into("<3H", data, 8, 0x8000, 0x8000, 0x8000)
    struct.pack_into("<H", data, 110, 16639)
    data[128] = 0x60
    return data


def vgm(wait):
    # Original PSG attenuation write followed by a wait and end of stream.
    data = bytearray(64) + bytes([0x50, 0x9f, wait, 0x66])
    struct.pack_into("<4sIII", data, 0, b"Vgm ", len(data)-4, 0x100, 3579545)
    return data


def generate(name, payloads, selections):
    files = []
    for path, data in sorted(payloads.items()):
        files.append(dict(path=path, sha256=hashlib.sha256(data).hexdigest(),
                          source_region="unknown", source="Original Builder synthetic fixture",
                          rights="CC0-1.0"))
    tracks = [dict(id=f"track-{n}", title=f"Study {n}", file=path, index=index)
              for n, (path, index) in enumerate(selections, 1)]
    soundtrack = dict(id="soundtrack-study", title="Synthetic studies", tracks=tracks)
    game = dict(id="game-study", title="Imaginary game", release_region="US",
                soundtracks=[soundtrack])
    manifest = dict(schema_version=1, collection_id=name, revision=1, games=[game], files=files)
    write_archive(name, manifest, payloads)


def write_archive(name, manifest, payloads):
    metadata = (json.dumps(manifest, indent=2) + "\n").encode("utf-8")
    with ZipFile(Path(__file__).parent / (name + ".cirruspack"), "w") as archive:
        for path, data in sorted({"manifest.json": metadata, **payloads}.items()):
            entry = ZipInfo(path, (1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, data)



def nsfe(mask, banked=False):
    def chunk(name, data):
        return struct.pack("<I4s", len(data), name) + data

    # Original synthetic RTS programs. Mask and memory layout exercise
    # structural interoperability. Hardware fidelity has separate Player tests.
    base = 0xfffe if not banked else 0x8000
    info = struct.pack("<3H4B", base, base, base, 2, mask, 4, 1)
    chunks = [(b"INFO", info)]
    if banked:
        chunks.append((b"BANK", bytes([0, 1])))
    chunks += [(b"DATA", b"\x60" * (4097 if banked else 3)),
               (b"auth", b"Study set\0Fixture ensemble\0CC0\0Builder\0"),
               (b"tlbl", b"First\0Second\0Third\0Click\0"),
               (b"taut", b"Artist A\0Artist B\0"),
               (b"plst", bytes([1, 0, 1, 3])), (b"psfx", bytes([3])),
               (b"time", struct.pack("<iii", 0, -1, 1200)),
               (b"fade", struct.pack("<ii", 0, 500)), (b"NEND", b"")]
    return b"NSFE" + b"".join(chunk(name, data) for name, data in chunks)


def generate_v2():
    # Migrate the v1 multi-nsf example while keeping all of its stable IDs.
    with ZipFile(Path(__file__).with_name("multi-nsf.cirruspack")) as old:
        manifest = json.loads(old.read("manifest.json"))
    manifest.update(schema_version=2, console="nes", revision=2)
    game = manifest["games"][0]
    payloads = {"music/study.nsf": nsf()}
    legacy = nsf()
    legacy[5] = 255
    for name, data, count in [("legacy.nsf", legacy, 2), ("base.nsfe", nsfe(0), 4),
                              ("mmc5.nsfe", nsfe(8, True), 4), ("sunsoft.nsfe", nsfe(32), 4)]:
        stem = name.split(".")[0]
        path = "music/" + name
        payloads[path] = data
        manifest["files"].append(dict(path=path, sha256=hashlib.sha256(data).hexdigest(),
                                      source_region="unknown", source="Original Builder study", rights="CC0-1.0"))
        tracks = [dict(id=f"{stem}-{i}", file=path, index=i, title=f"{stem} study {i}")
                  for i in range(1, count + 1)]
        tracks[0].update(composer="Fixture composer")
        tracks[-1].update(sound_effect=True)
        if name == "legacy.nsf":
            tracks[0].update(duration_ms=0, fade_ms=-1)
        game["soundtracks"].append(dict(id="disc-" + stem, title=stem, tracks=tracks,
                                        attribution="Original Builder ensemble"))
    write_archive("nes-v2", manifest, payloads)

    payloads["music/base.nsfe"] = payloads["music/base.nsfe"].replace(b"taut", b"RATE")
    rec = next(f for f in manifest["files"] if f["path"] == "music/base.nsfe")
    rec["sha256"] = hashlib.sha256(payloads["music/base.nsfe"]).hexdigest()
    write_archive("invalid-required-v2", manifest, payloads)

if __name__ == "__main__":
    generate("multi-nsf", {"music/study.nsf": nsf()},
             [("music/study.nsf", 1), ("music/study.nsf", 2)])
    generate("single-vgm", {"music/a.vgm": vgm(0x62), "music/b.vgm": vgm(0x63)},
             [("music/a.vgm", 1), ("music/b.vgm", 1)])

    generate_v2()
