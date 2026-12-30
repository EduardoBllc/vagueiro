# Gera os tipos do openapi.yaml, na api e no web, e as consultas do sqlc.
gerar:
    cd api && go generate ./...
    cd web && pnpm gerar
