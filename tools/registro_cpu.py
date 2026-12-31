"""Comprueba o vuelve a simular el registro local de combates v292."""

import argparse
import base64
import csv
import gzip
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import zlib

ROOT = Path(__file__).resolve().parents[1]
VIEWER = ROOT / "cmd" / "rakion" / "recorrido.html"
INDEX = "resultados-cpu-v292.html"
HIGHLIGHTS = "recorridos-cpu-v292.html"
ARCHERS = "contra-arqueras-cpu-v292.html"
ORDERS = "ordenes-cpu-v292.html"
ROUTES = "recorridos-cpu"
TABLES = {
    "arena": "batallas-cpu-v292.csv",
    "equipos": "equipos-cpu-v292.csv",
    "duelos": "duelos-cpu-v292.csv",
    "quintetos": "quintetos-cpu-v292.csv",
}
RETURN = "equipos-invertidos-cpu-v292.csv"
FIELDS = {
    "Bajas": "Kills", "Muertes": "Deaths", "Asistencias": "Assists", "Daño": "Damage",
    "Daño al objetivo": "Objective", "Invocaciones": "Casts", "Criaturas abatidas": "CellKills",
    "Bendiciones": "Heals", "Vida": "HP", "Armadura": "Armor",
}


def check(ok, message):
    if not ok:
        raise ValueError(message)


class Page:
    """Conserva la interfaz y sustituye únicamente el archivo JSON incrustado."""

    marker = '<script type="application/json" id="archive">'

    def __init__(self, path):
        start, found, rest = path.read_text(encoding="utf-8").partition(self.marker)
        payload, end, tail = rest.partition("</script>")
        check(found and end, f"Faltan los datos de {path}")
        self.template = start + self.marker + "@@DATOS@@" + end + tail
        self.data = json.loads(payload)


def write_page(path, data, template):
    check(template.count("@@DATOS@@") == 1, f"Plantilla incorrecta para {path}")
    text = json.dumps(data, ensure_ascii=False, separators=(",", ":"))
    with path.open("x", encoding="utf-8", newline="\n") as out:
        out.write(template.replace("@@DATOS@@", text.replace("<", "\\u003c")))


def split_table(text):
    """Una grabación individual siempre numera su partida como 1."""
    header, *lines = text.splitlines()
    games = {}
    for line in lines:
        number, body = line.split(";", 1)
        games.setdefault(number, [header]).append("1;" + body)
    return {n: "\n".join(rows) + "\n" for n, rows in games.items()}


def check_outcome(key, row, last, leaders, top):
    """En líderes y gólems, el bando con más bajas puede perder."""
    mode, reason = row["Modo"], row["Resultado"]
    actors = last["Actors"]
    teams = ("Azul", "Rojo")
    expected = None
    if mode == "Todos contra todos":
        if reason == "Tiempo agotado" or (reason == "Meta de bajas alcanzada" and top[0] == 5):
            expected = f"Puesto {top[1]:02d}" if top[0] else "Empate"
    elif reason == "Tiempo agotado":
        if mode == "Guerra de líderes":
            scores = [actors[i - 1]["HP"] for i in leaders]
        elif mode == "Guerra de gólems":
            hp = {u["Owner"]: u["HP"] for u in last.get("Units", [])}
            scores = [hp[-1], hp[-2]]
        else:
            scores = last["Score"]
        expected = "Empate" if scores[0] == scores[1] else teams[scores.index(max(scores))]
    elif mode == "Batalla por equipos" and reason == "Meta de bajas alcanzada":
        if 10 in last["Score"]:
            expected = teams[last["Score"].index(10)]
    elif mode == "Guerra de líderes" and reason == "Cayó el líder":
        for side, seat in enumerate(leaders):
            if actors[seat - 1]["HP"] == 0:
                expected = teams[1 - side]
    elif mode == "Guerra de gólems" and reason == "Equipo eliminado":
        for side in range(2):
            if not any(a["HP"] for a in actors[side::2]):
                expected = teams[1 - side]
    elif mode == "Guerra de gólems" and reason == "Gólem maestro destruido":
        for hit in last.get("Impacts", []):
            if hit.get("Down") and hit.get("Unit") in ("Maestro rojo", "Maestro azul"):
                expected = "Azul" if hit["Unit"] == "Maestro rojo" else "Rojo"
    check(row["Ganador"] == expected, f"{key} · el resultado no coincide con el final del combate")


def check_trace(key, game, bounds):
    rows = list(csv.DictReader(game["CSV"].splitlines(), delimiter=";"))
    n = len(rows)
    check(2 <= n <= 10 and n == int(rows[0]["Participantes"]), f"{key} · tamaño del grupo")
    trace = json.loads(gzip.decompress(base64.b64decode(game["Data"], validate=True)))
    frames = trace["Frames"]
    check(frames and frames[0]["T"] == 0, f"{key} · falta el inicio")
    if game.get("Orders"):
        times = {f["T"] for f in frames}
        for event in game["Orders"]:
            check(event["T"] in times, f"{key} · falta la muestra de la orden en {event['T']} ms")
    mode, leaders, labels = rows[0]["Modo"], trace["Leaders"], trace["Labels"]
    check(mode in ("Guerra de líderes", "Guerra de gólems", "Batalla por equipos", "Todos contra todos"),
          f"{key} · modo desconocido")
    for field in ("Mapa", "Modo", "Participantes", "Salida", "Segundos", "Resultado", "Ganador", "Formación", "Ronda"):
        check(all(r[field] == rows[0][field] for r in rows), f"{key} · {field} cambia entre puestos")
    if mode == "Guerra de líderes":
        check(len(leaders) == 2 and all(1 <= seat <= n and (seat - 1) % 2 == side
                                         for side, seat in enumerate(leaders)), f"{key} · líderes")
    else:
        check(leaders == [0, 0], f"{key} · líderes fuera de modalidad")
    x, z, w, h = bounds
    totals = [[0, 0, 0, 0, 0] for _ in rows]  # daño, bajas, muertes, objetivo y criaturas
    score = [0, 0]
    top = (0, 0)  # En individual gana el primero que alcanzó el máximo.
    solo = mode == "Todos contra todos"
    check((rows[0]["Salida"] == "Individual") == solo, f"{key} · salida")
    for i, row in enumerate(rows):
        team = f"Puesto {i+1:02d}" if solo else ("Azul", "Rojo")[i % 2]
        check(row["Equipo"] == team, f"{key} · equipo del puesto {i+1}")
    carrier = 0
    previous = -1
    hits = 0
    casts = [0] * n
    previous_cells = {}
    for frame in frames:
        t = frame["T"]
        if not 0 < t - previous <= 101 or len(frame["Actors"]) != n:
            raise ValueError(f"{key} · falta una muestra o un actor en {t} ms")
        previous = t
        for hit in frame.get("Impacts", []):
            src, dst = hit["From"], hit["To"]
            if not (0 <= src <= n and 0 <= dst <= n and hit["Amount"] > 0 and
                    (src or hit.get("By")) and (dst or hit.get("Unit"))):
                raise ValueError(f"{key} · impacto incorrecto en {t} ms")
            hits += 1
            unit, down = hit.get("Unit"), hit.get("Down")
            if src and dst and (src == dst or (not solo and src % 2 == dst % 2)):
                raise ValueError(f"{key} · daño al propio equipo en {t} ms")
            if src:
                totals[src - 1][0] += hit["Amount"]
                # Las invocaciones llevan el puesto de su dueño, los gólems no.
                if not dst or (dst == carrier and not unit):
                    totals[src - 1][3] += hit["Amount"]
                if down and unit:
                    totals[src - 1][4] += 1
            if down and not unit:
                if src:
                    totals[src - 1][1] += 1
                    if solo and totals[src - 1][1] > top[0]:
                        top = (totals[src - 1][1], src)
                totals[dst - 1][2] += 1
                # Las bajas por el entorno puntúan para el rival solo en Batalla por equipos.
                if mode == "Batalla por equipos" or (src and not solo):
                    score[dst % 2] += 1
                if dst == carrier:
                    carrier = 0
            if down and unit == "Gólem dorado":
                carrier = src
        if frame["Score"] != score:
            raise ValueError(f"{key} · marcador en {t} ms")
        # La espada también puede desaparecer por tiempo sin que caiga el portador.
        if not frame["Carrier"]:
            carrier = 0
        elif (frame["Carrier"] != carrier or mode != "Guerra de gólems" or
              not 1 <= carrier <= n or frame["Actors"][carrier - 1]["HP"] <= 0):
            raise ValueError(f"{key} · portador de la espada en {t} ms")
        # El visor sigue a la criatura por el puesto de quien la invocó.
        # Dos invocaciones consecutivas pueden tener el mismo nombre.
        cells = {}
        for unit in frame.get("Units", []):
            if not (-2 <= unit["Owner"] <= n and 0 <= unit["Name"] < len(labels) and unit["HP"] > 0):
                raise ValueError(f"{key} · criatura en {t} ms")
            owner = unit["Owner"]
            if owner > 0:
                if owner in cells or not labels[unit["Name"]]:
                    raise ValueError(f"{key} · criatura del puesto {owner} en {t} ms")
                cells[owner] = unit["Name"]
        for i, actor in enumerate(frame["Actors"]):
            seat = i + 1
            if actor["Casts"] != casts[i]:
                appeared = seat in cells or any(
                    hit["To"] == seat and hit.get("Unit") and hit.get("Down")
                    for hit in frame.get("Impacts", []))
                if actor["Casts"] != casts[i] + 1 or not appeared:
                    raise ValueError(f"{key} · invocación del puesto {seat} en {t} ms")
                casts[i] += 1
            elif seat in cells and previous_cells.get(seat) != cells[seat]:
                raise ValueError(f"{key} · criatura sin invocación del puesto {seat} en {t} ms")
            if not (0 <= actor["Action"] < len(labels) and labels[actor["Action"]] and
                    0 <= actor["Target"] < len(labels)):
                raise ValueError(f"{key} · acción u objetivo del puesto {i+1} en {t} ms")
            if totals[i] != [actor["Damage"], actor["Kills"], actor["Deaths"],
                             actor.get("Objective", 0), actor.get("CellKills", 0)]:
                raise ValueError(f"{key} · daño o bajas del puesto {i+1} en {t} ms")
            if not (x <= actor["X"] <= x + w and z <= actor["Z"] <= z + h):
                raise ValueError(f"{key} · puesto {i+1} fuera del mapa en {t} ms")
        previous_cells = cells
    last = frames[-1]
    check_outcome(key, rows[0], last, leaders, top)
    duration = float(rows[0]["Segundos"].replace(",", "."))
    check(abs(duration * 1000 - last["T"]) <= 6, f"{key} · duración")
    for i, (row, actor) in enumerate(zip(rows, last["Actors"])):
        check(int(row["Puesto"]) == i + 1, f"{key} · orden de los puestos")
        check(not labels[actor["Action"]].startswith("Reaparece en "),
              f"{key} · puesto {i+1} con reaparición pendiente al final de la ronda")
        for field, name in FIELDS.items():
            if int(row[field]) != actor.get(name, 0):
                raise ValueError(f"{key} · puesto {i+1} · {field}")
        points = actor["Kills"] if solo else score[i % 2]
        check(int(row["Marcador"]) == points, f"{key} · marcador del puesto {i+1}")
    return n, len(frames), hits


def verify(folder):
    index = Page(folder / INDEX).data
    expected = {}

    def add(key, text, name=None):
        if name:
            check((folder / name).read_text(encoding="utf-8") == text, f"{name} difiere del registro")
        for number, score in split_table(text).items():
            check(f"{key}-{number}" not in expected, f"{key}-{number} · partida repetida")
            expected[f"{key}-{number}"] = score

    check(len(index["csv"]) == len(TABLES), "Falta una serie del registro")
    for (key, name), table in zip(TABLES.items(), index["csv"]):
        add(key, table, name)
    for series in index["presets"]:
        check(all(line.endswith(";" + series["code"]) for line in series["csv"].splitlines()[1:]),
              f"Serie {series['id']} · el código no coincide con los resultados")
        add("serie-" + series["id"], series["csv"])
    add("vuelta", index["inverted"], RETURN)
    teams = split_table(index["csv"][1])
    returns = split_table(index["inverted"])
    check(set(returns) == {k for k, v in teams.items() if ";Guerra de gólems;" not in v},
          "Faltan vueltas o hay vueltas de gólems")
    for number, text in returns.items():
        original = teams[number].splitlines()[1].split(";")[-1]
        check(all(line.endswith(";" + reverse_code(original)) for line in text.splitlines()[1:]),
              f"vuelta-{number} · cambió la formación")
    main = Page(folder / HIGHLIGHTS).data
    check([g["ID"] for g in main["Games"]] == index["tracks"], "Enlaces de los recorridos destacados")
    check(len(set(index["tracks"])) == len(index["tracks"]) == 80, "Selección de recorridos incompleta")
    check(set(main["Maps"]) == set(index["maps"]), "Mapas del registro")
    seen = {}
    counts = [0, 0, 0]

    def visit(book, name=None):
        for game in book["Games"]:
            key = game["ID"]
            check(game["CSV"] == expected.get(key), f"{key} · difieren el recorrido y la tabla")
            arena = game["CSV"].splitlines()[1].split(";")[1]
            check(name is None or name == arena, f"{key} · recorrido en el mapa equivocado")
            if key in seen:
                check(seen[key] == game["Data"], f"{key} · dos recorridos distintos")
                continue
            seen[key] = game["Data"]
            for i, value in enumerate(check_trace(key, game, book["Maps"][arena]["Bounds"])):
                counts[i] += value

    visit(main)
    files = sorted((folder / ROUTES).glob("*.html"))
    check({p.stem for p in files} == set(main["Maps"]), "Lista de páginas por mapa")
    mapped = []
    for path in files:
        book = Page(path).data
        check(book["Maps"] == {path.stem: main["Maps"][path.stem]}, f"{path.name} · terreno")
        mapped.extend(g["ID"] for g in book["Games"])
        visit(book, path.stem)
    routes = {k for k in expected if not k.startswith(("arena-", "serie-"))}
    check(set(mapped) == routes and len(mapped) == len(routes), "Recorridos por mapa incompletos o repetidos")
    check(set(seen) == set(expected), f"Falta un recorrido de {len(expected)} partidas")
    check(len(seen) == 1718 and counts[0] == 12100, "Registro v292 incompleto")
    print(f"{len(seen)} partidas, {counts[0]} puestos, {counts[1]} muestras y {counts[2]} impactos")
    # El lote de arqueras se puede volver a generar por separado con --formaciones.
    if (folder / ARCHERS).exists() or (folder / ARCHERS).with_suffix(".csv").exists():
        verify_archers(folder / ARCHERS, main["Maps"])
    if (folder / ORDERS).exists() or (folder / ORDERS).with_suffix(".csv").exists():
        verify_orders(folder / ORDERS, main["Maps"])


def verify_archers(path, maps):
    book = Page(path).data
    table = split_table(path.with_suffix(".csv").read_text(encoding="utf-8"))
    check(len(book["Games"]) == len(table) == 240, "Lote contra arqueras incompleto")
    check(len(book["Maps"]) == 12 and all(maps.get(k) == v for k, v in book["Maps"].items()),
          "Terreno incorrecto en el lote contra arqueras")
    starts, returns = set(), set()
    classes = {"Mago": 1, "Espadachín": 2, "Ninja": 3, "Arquera": 4, "Herrero": 5}
    counts = [0, 0, 0]
    for i, game in enumerate(book["Games"], 1):
        key = f"Arqueras {i}"
        check(game["CSV"] == table.get(str(i)), f"{key} · difieren el recorrido y la tabla")
        rows = list(csv.DictReader(game["CSV"].splitlines(), delimiter=";"))
        archer_sides = sum(all(r["Clase"] == "Arquera" for r in rows[side::2]) for side in (0, 1))
        check(len(rows) == 10 and archer_sides == 1, f"{key} · se esperaba un equipo de cinco arqueras")
        row = rows[0]
        check(row["Modo"] == "Batalla por equipos" and row["Salida"] in ("Normal", "Invertida")
              and all(r["Nivel"] == "Veterano" and r["Invocaciones"] == "0" for r in rows),
              f"{key} · se esperaban veteranos sin invocaciones en Batalla por equipos")
        seats = "-".join(f'{classes[r["Clase"]]}vx' for r in rows)
        code = f'cpu1-{row["Mapa"]}-teamdeath-1-{seats}'
        if row["Salida"] == "Normal":
            starts.add(code)
        else:
            code = reverse_code(code)
            returns.add(code)
        check(row["Formación"] == code, f"{key} · código distinto de la formación")
        for j, value in enumerate(check_trace(key, game, book["Maps"][row["Mapa"]]["Bounds"])):
            counts[j] += value
    check(len(starts) == 120 and {reverse_code(c) for c in starts} == returns,
          "El lote contra arqueras debe tener 120 parejas con bases opuestas")
    print(f"Contra arqueras · {len(table)} partidas, {counts[0]} puestos, {counts[1]} muestras y {counts[2]} impactos")


COMMANDS = ("/juntos", "/defensa", "/ataque", "/libre")


def check_orders(key, game, row):
    plan = game["Plan"]
    check(row["Orden"] == plan and plan in (*COMMANDS, "alternar"), f"{key} · orden inicial")
    events = game["Orders"]
    check(events and events[0]["T"] == 0, f"{key} · falta la primera orden")
    last, previous, label, issued, calls, swaps = -1, None, None, -3000, 0, 0
    duration = round(float(row["Segundos"].replace(",", ".")) * 1000)
    for event in events:
        t, command = event["T"], event["Key"]
        check(last < t <= duration and event["Label"].strip(), f"{key} · objetivo sin texto o fuera de tiempo")
        if command != previous:
            expected = COMMANDS[calls % len(COMMANDS)] if plan == "alternar" else plan
            # El reloj del cliente acumula pasos de 1/60 s en precisión simple.
            check(command == expected and abs(t - issued - 3000) < 10, f"{key} · secuencia de órdenes")
            if plan == "alternar" and command == "/ataque" and row["Modo"] == "Batalla por equipos":
                # T se pulsa al comienzo del paso siguiente. El CSV redondea a centésimas.
                swaps += int(t + 1508 <= duration)
            issued = t
            calls += 1
        else:
            check(label != event["Label"], f"{key} · se repite el mismo objetivo")
        last, previous, label = t, command, event["Label"]
    check(calls == 1 if plan != "alternar" else duration - issued <= 3010, f"{key} · última orden")
    check(calls == int(row["Órdenes"]) and swaps == int(row["Pulsaciones de T"]), f"{key} · órdenes o cambios con T")
    return calls, len(events) - calls


def verify_orders(path, maps):
    book = Page(path).data
    with path.with_suffix(".csv").open(encoding="utf-8", newline="") as source:
        table = list(csv.DictReader(source, delimiter=";"))
    check(len(book["Games"]) == len(table) == 310, "Lote de órdenes incompleto")
    check(book["Maps"] == maps, "Terreno incorrecto en el lote de órdenes")
    counts = [0, 0, 0, 0, 0]
    groups, formations = {}, {}
    for i, (game, row) in enumerate(zip(book["Games"], table), 1):
        key = f"Órdenes {i}"
        seats = list(csv.DictReader(game["CSV"].splitlines(), delimiter=";"))
        check(row["Partida"] == str(i) and len(seats) == 10 and all(
            p["Nivel"] == "Veterano" and p["Invocaciones"] == "0" and p["Salida"] == "Normal"
            for p in seats), f"{key} · se esperaban diez veteranos sin invocaciones")
        for name in ("Mapa", "Modo", "Segundos", "Resultado", "Ganador"):
            check(row[name] == seats[0][name], f"{key} · {name}")
        blue, red, allies = seats[::2], seats[1::2], seats[2::2]
        check(row["Rival"] in ("Mismas clases", "Cinco arqueras"), f"{key} · rival")
        for name, player, rival in zip(("J1", "IA 2", "IA 4", "IA 6", "IA 8"), blue, red):
            check(player["Clase"] == row[name] and player["Daño"] == row["Daño " + name]
                  and rival["Clase"] == ("Arquera" if row["Rival"] == "Cinco arqueras" else player["Clase"]),
                  f"{key} · pareja de {name}")
        check(row["Bajas azules"] == blue[0]["Marcador"] and row["Bajas rojas"] == red[0]["Marcador"],
              f"{key} · marcador")
        for field in ("Daño", "Bajas", "Asistencias"):
            check(int(row[field + " aliados"]) == sum(int(p[field]) for p in allies), f"{key} · {field} aliados")
        check(int(row["Daño rojos"]) == sum(int(p["Daño"]) for p in red)
              and int(row["Aliados sin daño"]) == sum(p["Daño"] == "0" for p in allies), f"{key} · daño")
        group = row["Mapa"], row["Modo"], row["Rival"], int(row["Rotación"])
        check(formations.setdefault(group, seats[0]["Formación"]) == seats[0]["Formación"],
              f"{key} · cambió la formación al cambiar de orden")
        groups.setdefault(group, set()).add(row["Orden"])
        trace = check_trace(key, game, maps[row["Mapa"]]["Bounds"])
        for j, value in enumerate((*trace, *check_orders(key, game, row))):
            counts[j] += value
    check(len(groups) == 94 and sum(g[3] == 0 for g in groups) == 54, "Faltan comparaciones de órdenes")
    for (arena, mode, rival, shift), plans in groups.items():
        if shift:
            check(mode == "Guerra de gólems" and 1 <= shift <= 4 and rival == "Mismas clases"
                  and plans == {"/defensa"}, f"{arena} · rotación de defensores")
        else:
            check(plans == {*COMMANDS, "alternar"}, f"{arena} · comparación incompleta")
    print(f"Órdenes · {len(table)} partidas, {counts[0]} puestos, {counts[1]} muestras, {counts[2]} impactos, "
          f"{counts[3]} órdenes y {counts[4]} cambios de objetivo")


def reverse_code(code):
    fields = code.split("-")
    check(fields[3] == "1" and fields[2] in ("teamdeath", "boss"), f"Salida no reversible en {code}")
    fields[3] = "1r"
    return "-".join(fields)


def simulate(client, game, code):
    with tempfile.TemporaryDirectory() as temp:
        target = Path(temp) / "ronda.html"
        command = [str(client), "-serie-cpu", code, "-recorrido-cpu", str(target)]
        if code in TABLES:
            command.extend(["-arena", "todas"])
        if game:
            command.extend(["-game", str(game)])
        print(f"Simulando {code}", flush=True)
        with (Path(temp) / "cliente.log").open("wb+") as log:
            result = subprocess.run(command, stdout=log, stderr=log)
            if result.returncode:
                log.seek(max(0, log.tell() - 1500))
                raise ValueError(log.read().decode("utf-8", "replace"))
        return Page(target).data


def read_codes(path):
    """Una fila por código en texto o una por puesto en el CSV del registro."""
    codes = {}
    with path.open(encoding="utf-8-sig", newline="") as file:
        rows = csv.reader(file, delimiter=";", strict=True)
        column = None
        for row in rows:
            if not row or (len(row) == 1 and not row[0].strip()):
                continue
            if column is None:
                if "Formación" in row:
                    check(row.count("Formación") == 1, "Hay varias columnas Formación")
                    column = row.index("Formación")
                    continue
                check(len(row) == 1, "El CSV debe incluir la columna Formación")
                column = 0
            check(column < len(row), f"Falta la formación en la línea {rows.line_num}")
            code = row[column].strip().removeprefix("#")
            check(re.fullmatch(r"cpu1-[A-Za-z0-9-]{1,95}|(?:arena|equipos|duelos|quintetos)-[1-9][0-9]{0,4}", code),
                  f"Código no válido en la línea {rows.line_num}")
            codes[code] = None
    check(codes, "La selección no contiene formaciones")
    return list(codes)


def play_selection(path, target, run):
    """Vuelve a jugar cada serie completa una vez, incluso si el CSV se filtró."""
    codes = read_codes(path)
    check(not target.exists(), f"El destino ya existe. Elige otra carpeta para {target.name}")
    games, terrain, lines = [], {}, []
    for code in codes:
        book = run(code)
        rounds = int(code.split("-")[3].rstrip("r")) if code.startswith("cpu1-") else 1
        check(1 <= rounds <= 21 and len(book["Games"]) == rounds, f"{code} · número incorrecto de rondas")
        for name, layout in book["Maps"].items():
            check(terrain.setdefault(name, layout) == layout, f"{name} · cambió el terreno")
        for i, game in enumerate(book["Games"], 1):
            header, *rows = game["CSV"].splitlines()
            if not lines:
                lines.append(header)
            check(lines[0] == header and rows, f"{code} · tabla incompleta")
            row = rows[0].split(";")
            check(int(row[23]) == i and (not code.startswith("cpu1-") or row[24] == code),
                  f"{code} · cambió la formación o la ronda")
            check_trace(f"{code} · ronda {i}", game, book["Maps"][row[1]]["Bounds"])
            games.append(game)
            lines.extend(f"{len(games)};" + s.split(";", 1)[1] for s in rows)
    target.mkdir()
    write_page(target / "recorridos.html", {"Maps": terrain, "Games": games}, VIEWER.read_text(encoding="utf-8"))
    with (target / "partidas.csv").open("x", encoding="utf-8", newline="\n") as out:
        out.write("\n".join(lines) + "\n")
    selection = "1 formación" if len(codes) == 1 else f"{len(codes)} formaciones"
    matches = "1 partida" if len(games) == 1 else f"{len(games)} partidas"
    print(f"{selection}, {matches} y {len(lines) - 1} puestos en {target}")


def rebuild(source, target, run):
    # El registro ya contiene los nombres, las siete formaciones y el orden
    # de los enlaces. Generar siempre en una carpeta nueva protege la edición anterior.
    target.mkdir()
    (target / ROUTES).mkdir()
    report = Page(source / INDEX)
    index = report.data
    fresh, terrain = {}, {}

    def batch(key, code, single=None):
        book = run(code)
        for name, layout in book["Maps"].items():
            check(terrain.setdefault(name, layout) == layout, f"{name} · cambió el terreno")
        if single is not None:
            check(len(book["Games"]) == 1, f"{code} · se esperaba una sola vuelta")
        for n, game in enumerate(book["Games"], 1):
            fresh[f"{key}-{single or n}"] = game

    # Un cambio de plantilla requiere revisar también los títulos.
    def lineup(lines):
        return [(r[1:5], r[8:12], r[23:]) for r in csv.reader(lines, delimiter=";")]

    def table(key, old, name=None):
        result = [old.splitlines()[0]]
        for n, previous in split_table(old).items():
            entry = f"{key}-{n}"
            header, *lines = fresh[entry]["CSV"].splitlines()
            check(header == result[0], f"{entry} · cambió el encabezado")
            check(lineup(lines) == lineup(previous.splitlines()[1:]), f"{entry} · cambió la alineación")
            result.extend(n + ";" + s.split(";", 1)[1] for s in lines)
        text = "\n".join(result) + "\n"
        if name:
            with (target / name).open("x", encoding="utf-8", newline="\n") as out:
                out.write(text)
        return text

    for i, (key, name) in enumerate(TABLES.items()):
        batch(key, key)
        index["csv"][i] = table(key, index["csv"][i], name)
    for series in index["presets"]:
        key = "serie-" + series["id"]
        batch(key, series["code"])
        series["csv"] = table(key, series["csv"])
    for number, original in split_table(index["csv"][1]).items():
        if ";Guerra de gólems;" not in original:
            code = original.splitlines()[1].split(";")[-1]
            batch("vuelta", reverse_code(code), number)
    index["inverted"] = table("vuelta", index["inverted"], RETURN)
    # Las grabaciones de la revisión anterior pueden diferir de estos combates.
    index.pop("videos", None)
    write_page(target / INDEX, report.data, report.template)
    # La vista es la misma que incluye el ejecutable al guardar una serie.
    viewer = VIEWER.read_text(encoding="utf-8")
    pages = [source / HIGHLIGHTS, *sorted((source / ROUTES).glob("*.html"))]
    for path in pages:
        page = Page(path)
        for name in page.data["Maps"]:
            page.data["Maps"][name] = terrain[name]
        for game in page.data["Games"]:
            game.update(fresh[game["ID"]])
        write_page(target / path.relative_to(source), page.data, viewer)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group()
    source.add_argument("--origen", type=Path, default=ROOT / "docs", help="Directorio del registro")
    source.add_argument("--formaciones", type=Path, help="Repetir un CSV o una lista de códigos con --recrear")
    parser.add_argument("--recrear", type=Path, help="Nueva carpeta para las tablas y los recorridos")
    exe = "rakion.exe" if os.name == "nt" else "rakion"
    parser.add_argument("--cliente", type=Path, default=ROOT / "bin" / exe)
    parser.add_argument("--juego", type=Path, help="Carpeta de los paquetes v292")
    args = parser.parse_args()
    if args.formaciones and not args.recrear:
        parser.error("--formaciones requiere --recrear y el nombre de una carpeta nueva")

    def run(code):
        return simulate(args.cliente.resolve(), args.juego, code)

    try:
        if args.formaciones:
            play_selection(args.formaciones, args.recrear, run)
            return
        if args.recrear:
            rebuild(args.origen, args.recrear, run)
        verify(args.recrear or args.origen)
    except (OSError, ValueError, KeyError, IndexError, TypeError, EOFError, zlib.error, csv.Error) as error:
        parser.exit(1, f"No se pudo comprobar el registro. {error}\n")


if __name__ == "__main__":
    main()
