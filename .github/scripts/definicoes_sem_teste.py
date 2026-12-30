"""Lista os itens de docs/definicoes/ que nenhum teste cita. Só informa: nunca falha por item sem teste."""

import re
import subprocess
import textwrap
from pathlib import Path

RAIZ = Path(__file__).resolve().parents[2]
TESTES = ("*_test.go", "*.spec.ts")
LARGURA = 110

ITEM = re.compile(r"^- \*\*((?:RN|RF|RNF)\d+)\*\* — (.+(?:\n  .+)*)", re.MULTILINE)
CITACAO = re.compile(r"^\s*// ((?:RN|RF|RNF)\d+(?:, (?:RN|RF|RNF)\d+)*)$", re.MULTILINE)

# Inclui o teste ainda fora do git, sem entrar em node_modules.
listagem = subprocess.run(
    ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--deduplicate", "--", *TESTES],
    cwd=RAIZ,
    check=True,
    capture_output=True,
    text=True,
)
testes = [RAIZ / nome for nome in listagem.stdout.split("\0") if nome]
citados = {
    item
    for teste in testes
    if teste.exists()
    for citacao in CITACAO.findall(teste.read_text(encoding="utf-8"))
    for item in citacao.split(", ")
}

definidos = [
    item
    for arquivo in sorted((RAIZ / "docs/definicoes").glob("*.md"))
    for item in ITEM.findall(arquivo.read_text(encoding="utf-8"))
]
sem_teste = [(item, texto) for item, texto in definidos if item not in citados]

for item, texto in sem_teste:
    print(textwrap.shorten(f"{item}: {texto}", LARGURA, placeholder="…"))
print(f"\n{len(sem_teste)} de {len(definidos)} definições sem teste.")
