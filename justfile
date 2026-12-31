_listar:
    @just --list --unsorted

# Prepara o clone: hooks do git, configuração de desenvolvimento, dependências e navegador do E2E.
preparar: _dependencias-web
    lefthook install
    test -e api/.env || install -m 600 api/.env.exemplo api/.env
    cd api && go mod download
    cd web && pnpm exec playwright install --only-shell chromium

_dependencias-web:
    cd web && pnpm install --frozen-lockfile

# Sobe a api e o web em desenvolvimento.
[parallel]
rodar: rodar-api rodar-web

# Sobe só a api.
rodar-api:
    cd api && go run ./cmd/vagueiro

# Sobe só o web, que recarrega a cada mudança.
rodar-web:
    cd web && pnpm start

# Portão local: lint, formatação, tipos, versões exatas e testes. Rode antes do PR.
verificar: verificar-api verificar-web testar-e2e

# Portão só da api.
verificar-api: && testar-api
    cd api && go tool -modfile=ferramentas/golangci-lint/go.mod golangci-lint run

# Portão só do web.
verificar-web: && testar-web
    python3 .github/scripts/verificar_versoes.py web/package.json
    cd web && pnpm typecheck
    cd web && pnpm lint
    cd web && pnpm format:check

# Roda os testes.
testar: testar-api testar-web testar-e2e

# Testes só da api.
testar-api:
    cd api && go test ./...

# Testes só do web.
testar-web:
    cd web && pnpm test --watch=false

# Testes de ponta a ponta, no navegador, contra o executável compilado na hora.
testar-e2e: compilar
    cd web && pnpm e2e

# Lista as definições que nenhum teste cita.
definicoes-sem-teste:
    @python3 .github/scripts/definicoes_sem_teste.py

# Corrige a formatação.
formatar:
    cd api && go tool -modfile=ferramentas/golangci-lint/go.mod golangci-lint fmt
    cd web && pnpm format

# Gera os tipos do openapi.yaml, na api e no web, e as consultas do sqlc.
gerar:
    cd api && go generate ./...
    cd web && pnpm gerar

# Compila o executável único, com o web embutido, em api/bin/vagueiro.
compilar:
    cd web && pnpm build
    find api/internal/web/dist -mindepth 1 ! -name .gitkeep -delete
    cp -r web/dist/web/browser/. api/internal/web/dist/
    cd api && go build -o bin/vagueiro ./cmd/vagueiro

# Instala ou atualiza a produção com a versão do checkout e a põe no ar. Só o dono do computador roda.
instalar: _dependencias-web compilar
    #!/bin/sh
    set -eu
    pasta={{ quote(data_directory() / "vagueiro") }}
    executavel={{ quote(executable_directory() / "vagueiro") }}
    servico={{ quote(config_directory() / "systemd/user/vagueiro.service") }}

    install -d -m 700 "$pasta"
    if [ ! -e "$pasta/.env" ]; then
        # Porta diferente da de desenvolvimento, para os dois rodarem juntos.
        (umask 077 && sed -e 's/^VAGUEIRO_PORTA=.*/VAGUEIRO_PORTA=7080/' \
            -e 's/^VAGUEIRO_PASTA_DADOS=.*/VAGUEIRO_PASTA_DADOS=./' api/.env.exemplo > "$pasta/.env")
    fi
    install -D -m 755 api/bin/vagueiro "$executavel"
    install -d "$(dirname "$servico")"
    cat > "$servico" <<FIM
    [Unit]
    Description=vagueiro

    [Service]
    WorkingDirectory=$pasta
    ExecStart="$executavel"
    Restart=on-failure

    [Install]
    WantedBy=default.target
    FIM

    systemctl --user daemon-reload
    systemctl --user enable vagueiro
    systemctl --user restart vagueiro
