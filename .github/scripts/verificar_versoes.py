"""Barra dependência sem versão exata nos package.json passados como argumento (RNF29)."""

import json
import re
import sys

GRUPOS = ("dependencies", "devDependencies", "optionalDependencies")
EXATA = re.compile(r"\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?")

faixas = []
for caminho in sys.argv[1:]:
    with open(caminho, encoding="utf-8") as arquivo:
        manifesto = json.load(arquivo)
    faixas += [
        f"{caminho}: {nome} {versao}"
        for grupo in GRUPOS
        for nome, versao in manifesto.get(grupo, {}).items()
        if not EXATA.fullmatch(versao)
    ]

if faixas:
    sys.exit("Dependência sem versão exata:\n" + "\n".join(faixas))
