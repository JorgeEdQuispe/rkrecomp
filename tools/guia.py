"""Convierte una guía de campaña entre filas de texto y el archivo del juego."""

import argparse
import gzip
import math
from pathlib import Path
import struct
import sys
import zlib


HEADER = struct.Struct("<3sBI")
SAMPLE = struct.Struct("<ffHdd")
VERSION = b"RK\x01"


def pack(text, players):
    tracks = [bytearray() for _ in range(players)]
    count = 0
    for number, line in enumerate(text.splitlines(), 1):
        if not line.strip():
            continue
        try:
            x, z, buttons, yaw, pitch = line.split()
            x, z, yaw, pitch = map(float, (x, z, yaw, pitch))
            if not (x*x + z*z <= 1.00001 and math.isfinite(yaw) and -1.1 <= pitch <= 1.45):
                raise ValueError
            sample = SAMPLE.pack(x, z, int(buttons), yaw, pitch)
        except (ValueError, OverflowError, struct.error) as error:
            raise ValueError(f"entrada inválida en la fila {number}") from error
        tracks[count % players].extend(sample)
        count += 1
    if not count or count % players:
        raise ValueError("faltan entradas de algún jugador")
    data = bytearray(HEADER.pack(VERSION, players, count // players))
    for track in tracks:
        for column in range(SAMPLE.size):
            data.extend(track[column::SAMPLE.size])
    return gzip.compress(data, compresslevel=9, mtime=0)


def unpack(packed):
    data = gzip.decompress(packed)
    version, players, frames = HEADER.unpack_from(data)
    if version != VERSION or not 1 <= players <= 4 or not frames:
        raise ValueError("cabecera de guía inválida")
    if len(data) != HEADER.size + SAMPLE.size * players * frames:
        raise ValueError("tamaño de guía inválido")
    tracks = []
    for player in range(players):
        track = bytearray(frames * SAMPLE.size)
        for column in range(SAMPLE.size):
            start = HEADER.size + (player * SAMPLE.size + column) * frames
            track[column::SAMPLE.size] = data[start:start + frames]
        tracks.append(track)
    for frame in range(frames):
        for track in tracks:
            x, z, buttons, yaw, pitch = SAMPLE.unpack_from(track, frame * SAMPLE.size)
            yield f"{x:.9g} {z:.9g} {buttons} {yaw:.17g} {pitch:.17g}"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archivo", type=Path)
    parser.add_argument("--guardar", type=int, choices=range(1, 5), metavar="JUGADORES",
                        help="leer texto y emitir una guía para 1 a 4 jugadores")
    args = parser.parse_args()
    try:
        content = args.archivo.read_bytes()
        if args.guardar:
            if sys.stdout.isatty():
                parser.error("redirige la salida a un archivo .bin.gz")
            if content.startswith(b"\x1f\x8b"):
                content = gzip.decompress(content)
            sys.stdout.buffer.write(pack(content, args.guardar))
        else:
            for row in unpack(content):
                print(row)
    except (ValueError, OverflowError, EOFError, OSError, struct.error, zlib.error) as error:
        parser.error(str(error))
