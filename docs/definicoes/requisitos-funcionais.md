# Requisitos funcionais (RF)

## Base

- **RF01** — Importar a base de um arquivo Markdown: a IA propõe os itens, a pessoa revisa e confirma
  (RN01).
- **RF02** — Ver, criar, editar, inativar, reativar e remover os itens da base e as ressalvas, conforme a
  RN18 e a RN19. O perfil é único: só é visto e editado.
- **RF03** — Exportar a base em Markdown.

## Vagas

- **RF04** — Cadastrar uma vaga colando o texto e, opcionalmente, o link.
- **RF05** — Buscar vagas na Gupy, no ProgramaThor e nos repositórios `backend-br/vagas` e
  `frontendbr/vagas`.
- **RF06** — Ler os alertas de vagas do LinkedIn, do Indeed e do InfoJobs numa caixa de e-mail
  exclusiva. A vaga chega sem descrição, que a pessoa cola depois de abrir o link.
- **RF07** — Buscar todo dia às 19:00, horário configurável, e a pedido da pessoa. A busca perdida com
  o app fechado roda quando ele inicia.
- **RF08** — Registrar cada busca, com o resultado de cada fonte: se deu certo, quantas vagas trouxe e
  o erro.
- **RF09** — Aplicar os filtros (RN05) e configurá-los.
- **RF10** — Analisar por IA as vagas que passaram pelos filtros: requisitos atendidos, atendidos em
  parte e não atendidos, com os itens da base que os sustentam, a aderência e o motivo dela. Cada
  busca analisa até 30 vagas, limite configurável; as outras ficam pendentes e visíveis.
- **RF11** — Mostrar as vagas novas por aderência, as sem descrição, as pendentes e as eliminadas, com
  o estado de cada fonte na última busca.
- **RF12** — Responder a uma lacuna descrevendo a experiência que falta na base. O vagueiro propõe o
  item, que segue a RN01.

## Currículo

- **RF13** — Gerar o currículo de uma vaga em PDF, em português ou inglês conforme o anúncio, com
  opção de trocar o idioma.
- **RF14** — Mostrar a prévia do PDF e os itens de origem de cada frase.
- **RF15** — Pedir ajustes em texto. Cada ajuste cria uma versão, e as anteriores ficam guardadas.
- **RF16** — Conferir cada versão antes de liberá-la (RN14): por código, a origem, as tecnologias e os
  dados da RN11; por IA, numa chamada separada, se a frase não diz mais que a origem e respeita as
  ressalvas.

## Candidaturas

- **RF17** — Acompanhar cada candidatura: etapa, desfecho, datas, contatos, anotações e a versão do
  currículo enviada.
- **RF18** — Notificar no computador ao fim da busca diária: vagas de aderência forte, candidaturas
  para retorno e fontes que falharam. Sem nenhum deles, não notifica. Clicar abre o app.

## Operação

- **RF19** — Mostrar o estado do banco, da IA e das fontes numa página de status.
- **RF20** — Demonstração: pessoa, vagas e empresas fictícias, respostas de IA gravadas e currículos
  prontos. O que o visitante muda vale só para a visita dele.
