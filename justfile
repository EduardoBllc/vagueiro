# Gera os tipos da api e do web a partir do openapi.yaml.
gerar:
    cd api && go generate ./...
    cd web && pnpm gerar
