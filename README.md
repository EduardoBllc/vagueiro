# vagueiro

Reúne vagas de desenvolvimento, compara cada uma com a sua experiência e monta um currículo em que
toda frase tem origem comprovada.

Procurar vaga é abrir vários portais, reler anúncios parecidos e reescrever o currículo a cada
candidatura. O vagueiro junta esse trabalho num app que roda no seu computador:

1. **Base**: você registra o que pode comprovar, como experiências, projetos e tecnologias, e o que o
   currículo não pode dizer.
2. **Vagas**: ele busca os anúncios, junta os repetidos e separa os que não servem, sempre com o motivo.
3. **Análise**: a IA compara cada vaga com a base e mostra o que você atende e o que falta.
4. **Currículo**: ele monta um PDF para a vaga e confere cada frase com a base. A que não tem origem não
   entra.
5. **Candidatura**: você se candidata, e ele acompanha as etapas. Ele nunca age em seu nome.

As [definições](docs/definicoes/) descrevem o app completo. O que já existe e o que falta está nas
[milestones](https://github.com/EduardoBllc/vagueiro/milestones?state=all).

## Escolhas principais

| Escolha | Por quê |
| --- | --- |
| Tudo roda na máquina da pessoa | currículo e histórico profissional são dados pessoais: ficam no computador, o app escuta só em `127.0.0.1`, e só saem os trechos que a IA analisa |
| Um executável só, com o web embutido e SQLite em arquivo | um processo para rodar e um arquivo de banco para guardar, sem servidor de banco para manter |
| Api em Go, com `net/http` e SQL escrito à mão | poucas dependências; o sqlc gera o código das consultas, conferidas com o esquema antes de o app rodar |
| Web em Angular com Spartan UI | formulários, rotas e testes no próprio framework, e componentes acessíveis cujo código fica no repo |
| Contrato OpenAPI escrito antes do código | os tipos dos dois lados saem dele, e uma mudança incompatível quebra a compilação |
| IA pelo Claude Code instalado na máquina | usa a assinatura que a pessoa já tem, e um dublê entra no lugar dele nos testes |
| Cada frase do currículo cita a origem | a IA pode inventar; a citação permite conferir, por código e por outra chamada de IA |

As regras por trás delas estão nos [requisitos não funcionais](docs/definicoes/requisitos-nao-funcionais.md)
e nas [regras de negócio](docs/definicoes/regras-de-negocio.md).

## Do clone ao app rodando

Os comandos são para um terminal no Linux. Instale antes:

- [Git](https://git-scm.com/downloads);
- [just](https://just.systems/man/en/packages.html) 1.42 ou mais novo, que roda os comandos do projeto;
- [Go](https://go.dev/doc/install) 1.21 ou mais novo, que baixa sozinho a versão mínima declarada em
  [api/go.mod](api/go.mod) quando a instalada é mais antiga;
- [pnpm](https://pnpm.io/installation), que baixa sozinho as versões dele mesmo e do Node fixadas em
  [web/package.json](web/package.json);
- Python 3, para o portão local e os hooks do git;
- [lefthook](https://lefthook.dev/install/) e
  [gitleaks](https://github.com/gitleaks/gitleaks#installing), para os hooks do git, que conferem os
  arquivos staged, a mensagem do commit e o nome da branch.

Clone o repo, prepare o ambiente e suba a api e o web:

```sh
git clone https://github.com/EduardoBllc/vagueiro.git
cd vagueiro
just preparar
just rodar
```

O `just preparar` ativa os hooks do git, cria a configuração de desenvolvimento e baixa as dependências e o
navegador dos testes de ponta a ponta, do [Playwright](https://playwright.dev/docs/browsers).

Abra <http://localhost:4200/status>: a página diz "Tudo no ar" quando a api e o banco respondem. Para
parar, use `Ctrl+C`.

## Desenvolvimento

O caminho de uma mudança, da issue ao merge, está no [CONTRIBUTING.md](CONTRIBUTING.md). Em
desenvolvimento, a página em <http://localhost:4200> recarrega a cada mudança e repassa `/api` para a api,
em <http://127.0.0.1:7070>. Mudança na api pede parar e rodar de novo o `just rodar`.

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

## Versões

Cada versão é uma tag na `main`, `vX.Y.Z`, com [versionamento semântico](https://semver.org/lang/pt-BR/):

- **X**: atualizar exige um passo manual, como mudar a configuração;
- **Y**: há funcionalidade nova;
- **Z**: só há correções.

Enquanto X é 0, a mudança que exige passo manual aumenta Y.

Para marcar uma versão, com a `main` em dia:

```sh
git switch main
git pull
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

## Instalação e atualização

Só o dono do computador roda estes comandos, nunca um agente de IA. É preciso Linux com systemd, além do
just, do Go e do pnpm listados em [Do clone ao app rodando](#do-clone-ao-app-rodando).

Na pasta do clone, escolha uma [versão](https://github.com/EduardoBllc/vagueiro/tags) e instale. Para
atualizar, faça antes um [backup](#backup), porque a versão nova pode migrar o banco, e repita os comandos
com a tag nova:

```sh
git fetch --tags
git switch --detach v0.1.0
just instalar
```

O `just instalar` compila o executável, copia-o para `~/.local/bin/vagueiro` e reinicia o serviço de
usuário do systemd, que passa a iniciar com o login. A página abre em <http://127.0.0.1:7080>.

A pasta do executável precisa estar no `PATH` para o comando `vagueiro` funcionar no terminal. Se
`$XDG_BIN_HOME` estiver definida, é ela que vale no lugar de `~/.local/bin`.

A configuração e os dados ficam em `~/.local/share/vagueiro`, ou em `$XDG_DATA_HOME/vagueiro` quando a
variável está definida. O `.env` dessa pasta é criado na primeira instalação e nunca é sobrescrito. Depois
de mudá-lo, reinicie o serviço:

```sh
systemctl --user restart vagueiro
```

Para ver o estado e o log:

```sh
systemctl --user status vagueiro
journalctl --user -u vagueiro
```

## Backup

Rode na pasta em que o app roda, para ele achar a configuração: na instalação, a
`~/.local/share/vagueiro`; em desenvolvimento, a `api/`. O backup pode ser feito com o app no ar,
e o arquivo não pode existir. Guarde-o fora da pasta de dados, de preferência em outro disco:

```sh
vagueiro backup /caminho/vagueiro-backup.db
```

Para restaurar, pare o app antes; na instalação, com `systemctl --user stop vagueiro`, e depois suba-o de
novo com `systemctl --user start vagueiro`. O banco que estava em uso fica guardado na pasta de dados, com
`.anterior-` e a data no nome:

```sh
vagueiro restaurar /caminho/vagueiro-backup.db
```

Em desenvolvimento, o executável é o `api/bin/vagueiro`, gerado pelo `just compilar`.
