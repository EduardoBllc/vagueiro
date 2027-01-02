# Requisitos não funcionais (RNF)

## Ambientes

- **RNF01** — O vagueiro é um executável só, com a api, o web embutido, o agendador e o banco SQLite
  em arquivo. Roda na máquina da pessoa.
- **RNF02** — Produção é a instalação da pessoa, com os dados em `$XDG_DATA_HOME/vagueiro`.
  Desenvolvimento usa uma pasta de dados própria dentro do repo, fora do git, e outra porta.
- **RNF03** — Agentes de IA nunca usam a produção: não leem nem escrevem a pasta de dados dela, nem a
  porta. Testes rodam com banco temporário; experimentos, só no desenvolvimento.
- **RNF04** — Testes e CI nunca chamam a IA, as fontes ou a caixa de e-mail reais: usam dublês e
  exemplos sem dados pessoais.

## Segurança e privacidade

- **RNF05** — O app escuta só em `127.0.0.1` e recusa requisição com `Host` ou `Origin` que não seja o
  dele. Não há login.
- **RNF06** — A pasta de dados e a configuração têm permissão só para a pessoa. Base, banco,
  currículos e credenciais nunca entram no repo.
- **RNF07** — Conteúdo da base, de currículos, vagas e e-mails, e credenciais nunca aparecem em log nem
  em mensagem de erro.
- **RNF08** — Texto de anúncio e de e-mail não é confiável. A IA que o lê roda sem ferramentas, sem
  acesso a arquivos e com resposta em formato fixo, validada antes do uso.
- **RNF09** — O PDF é gerado com o conteúdo escapado e sem acesso à rede.
- **RNF10** — Nenhum robô acessa o LinkedIn, com ou sem conta, e o app não abre sozinho os links dos
  alertas.
- **RNF11** — A caixa de alertas é uma conta de e-mail exclusiva, nunca a pessoal.

## Integrações

- **RNF12** — A IA é o Claude Code instalado na máquina, com a assinatura da pessoa, atrás de uma
  interface com um dublê para testes e demonstração. Fora do ar ou no limite de uso, a análise fica
  pendente, com o motivo.
- **RNF13** — As fontes são consultadas em paralelo, cada uma com limite de tempo e de páginas. A falha
  de uma não impede as outras. Resposta fora do formato esperado é falha, nunca lista vazia.
- **RNF14** — Só entra fonte cujos termos não proíbam a consulta automática.
- **RNF15** — Só uma busca roda de cada vez. O que estava em andamento quando o app parou fica como
  interrompido e pode ser refeito.

## Currículo

- **RNF16** — O PDF tem um modelo só, com uma coluna e texto selecionável, meta de uma página e no
  máximo duas.

## Stack

- **RNF17** — Um repo com `api/` e `web/`, cada um com manifesto e lock próprios.
- **RNF18** — Api em Go, com `net/http`, SQL escrito à mão e código gerado pelo sqlc. O driver do SQLite
  não usa cgo.
- **RNF19** — Web em Angular com Spartan UI e pnpm.
- **RNF20** — O contrato entre api e web é um arquivo OpenAPI escrito antes do código. Dele são gerados
  os tipos dos dois lados.
- **RNF29** — Toda dependência é declarada na versão exata, sem faixa nem versão móvel: pacotes,
  ferramentas, imagens e actions do CI.

## Dados

- **RNF21** — As migrações são versionadas e aplicadas quando o app inicia.
- **RNF22** — Datas e horas são gravadas em UTC; o fuso local aparece só na exibição.
- **RNF23** — Um comando faz o backup do banco com o app rodando, e outro restaura.

## Operação

- **RNF24** — A configuração vem de variáveis de ambiente ou de um arquivo, é tipada e validada ao
  iniciar. Valor inválido impede o app de subir.
- **RNF25** — O log sai em stdout, com nível configurável e uma linha por requisição: método, rota,
  status e duração.
- **RNF26** — Todo erro da api tem o mesmo formato JSON, com mensagem legível, que o web mostra. Erro
  inesperado responde 500 e vai para o log com o stack trace.
- **RNF27** — Versões são tags semânticas na `main`. A instalação compila o executável na máquina, por
  um comando, e o app inicia com o login da pessoa.
- **RNF28** — A interface é em português e segue as regras de acessibilidade do angular-eslint.
- **RNF30** — A página nunca rola inteira: ocupa a altura da janela, e só o conteúdo rola. Topo e menus
  ficam sempre visíveis.
- **RNF31** — Ações comuns sobre um item, como editar, remover, inativar e reativar, aparecem como ícone,
  sem texto ao lado. O nome da ação aparece ao passar o mouse ou focar pelo teclado e é lido por leitor
  de tela.
