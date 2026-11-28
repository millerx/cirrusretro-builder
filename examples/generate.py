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
    metadata = (json.dumps(manifest, indent=2) + "\n").encode("utf-8")
    with ZipFile(Path(__file__).with_name(name + ".cirruspack"), "w") as archive:
        for path, data in sorted({"manifest.json": metadata, **payloads}.items()):
            entry = ZipInfo(path, (1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, data)


if __name__ == "__main__":
    generate("multi-nsf", {"music/study.nsf": nsf()},
             [("music/study.nsf", 1), ("music/study.nsf", 2)])
    generate("single-vgm", {"music/a.vgm": vgm(0x62), "music/b.vgm": vgm(0x63)},
             [("music/a.vgm", 1), ("music/b.vgm", 1)])
