# vagueiro

Reúne vagas de desenvolvimento, compara cada uma com a sua experiência e monta um currículo em que
toda frase tem origem comprovada.

Em construção: a [milestone 0](https://github.com/EduardoBllc/vagueiro/milestones) monta a fundação do
projeto. O que ele faz e como se comporta está nas [definições](docs/definicoes/).

## Desenvolvimento

Os hooks do git conferem os arquivos staged, a mensagem do commit e o nome da branch. Precisam do
[lefthook](https://lefthook.dev/installation/), do
[gitleaks](https://github.com/gitleaks/gitleaks#installing) e do Python 3, e são ativados uma vez por clone:

```sh
lefthook install
```

A api precisa do [Go](https://go.dev/doc/install) 1.21 ou mais novo, que baixa sozinho a versão
mínima declarada em [api/go.mod](api/go.mod) quando a instalada é mais antiga:

```sh
cd api
install -m 600 .env.exemplo .env
go run ./cmd/vagueiro
```

A configuração está descrita em [api/.env.exemplo](api/.env.exemplo). O app lê o `.env` da pasta em
que roda, e a variável de ambiente de mesmo nome vence o arquivo.

A api responde em <http://127.0.0.1:7070/api/health>.

O banco SQLite fica na pasta de dados, e as migrações pendentes são aplicadas quando o app inicia. Elas
ficam em [api/internal/banco/migracoes/](api/internal/banco/migracoes/), e as consultas, em
[api/internal/banco/consultas/](api/internal/banco/consultas/). Depois de mudar um `.sql`, rode `just gerar`
e versione o resultado.

Verificações da api, com o [golangci-lint](https://golangci-lint.run) na versão fixada em
[api/ferramentas/](api/ferramentas/). A primeira execução demora mais, porque o compila:

```sh
cd api
go tool -modfile=ferramentas/golangci-lint.mod golangci-lint run
```

Trocar `run` por `fmt` corrige a formatação.

O web precisa do [pnpm](https://pnpm.io/installation), que baixa sozinho as versões dele mesmo e do
Node fixadas em [web/package.json](web/package.json):

```sh
cd web
pnpm install && pnpm start
```

A página abre em <http://localhost:4200>.

Verificações do web, com regras de acessibilidade nos templates:

```sh
cd web
pnpm typecheck && pnpm lint && pnpm format:check
```

`pnpm format` corrige a formatação.

O contrato entre os dois é o [openapi.yaml](openapi.yaml). Depois de mudá-lo, gere de novo os tipos da
api e do web, com o [just](https://just.systems/man/en/packages.html), e versione o resultado:

```sh
just gerar
```
