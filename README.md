# vagueiro

Reúne vagas de desenvolvimento, compara cada uma com a sua experiência e monta um currículo em que
toda frase tem origem comprovada.

Em construção: a [milestone 0](https://github.com/EduardoBllc/vagueiro/milestones) monta a fundação do
projeto. O que ele faz e como se comporta está nas [definições](docs/definicoes/).

## Desenvolvimento

Instale antes:

- [just](https://just.systems/man/en/packages.html) 1.42 ou mais novo, que roda os comandos do projeto;
- [Go](https://go.dev/doc/install) 1.21 ou mais novo, que baixa sozinho a versão mínima declarada em
  [api/go.mod](api/go.mod) quando a instalada é mais antiga;
- [pnpm](https://pnpm.io/installation), que baixa sozinho as versões dele mesmo e do Node fixadas em
  [web/package.json](web/package.json);
- Python 3, para o portão local e os hooks do git;
- [lefthook](https://lefthook.dev/installation/) e
  [gitleaks](https://github.com/gitleaks/gitleaks#installing), para os hooks do git, que conferem os
  arquivos staged, a mensagem do commit e o nome da branch.

Num clone novo, prepare o ambiente e suba a api e o web:

```sh
just preparar
just rodar
```

O `just preparar` também baixa o navegador dos testes de ponta a ponta, do
[Playwright](https://playwright.dev/docs/browsers).

A página abre em <http://localhost:4200>, que repassa `/api` para a api. Ela responde em <http://127.0.0.1:7070/api/health>.

Antes do PR, rode o portão local. A primeira execução demora mais, porque compila o
[golangci-lint](https://golangci-lint.run) na versão fixada em [api/ferramentas/](api/ferramentas/):

```sh
just verificar
```

Para compilar o executável único, com a api e o web embutido, em `api/bin/vagueiro`:

```sh
just compilar
```

`just` sem argumento lista todos os comandos.

### Configuração

O `just preparar` cria o `api/.env` a partir de [api/.env.exemplo](api/.env.exemplo), que descreve cada
chave. O app lê o `.env` da pasta em que roda, e a variável de ambiente de mesmo nome vence o arquivo.

### Banco e contrato

O banco SQLite fica na pasta de dados, e as migrações pendentes são aplicadas quando o app inicia. Elas
ficam em [api/internal/banco/migracoes/](api/internal/banco/migracoes/), e as consultas, em
[api/internal/banco/consultas/](api/internal/banco/consultas/). O contrato entre a api e o web é o
[openapi.yaml](openapi.yaml).

Depois de mudar um `.sql` ou o contrato, rode `just gerar` e versione o resultado.

## Backup

Rode na pasta em que o app roda, para ele achar a configuração. O backup pode ser feito com o app no ar,
e o arquivo não pode existir. Guarde-o fora da pasta de dados, de preferência em outro disco:

```sh
vagueiro backup /caminho/vagueiro-backup.db
```

Para restaurar, pare o app antes. O banco que estava em uso fica guardado na pasta de dados, com
`.anterior-` e a data no nome:

```sh
vagueiro restaurar /caminho/vagueiro-backup.db
```

Em desenvolvimento, o executável é o `api/bin/vagueiro`, gerado pelo `just compilar`.
