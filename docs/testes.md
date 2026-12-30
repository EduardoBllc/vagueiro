# Testes

O que se testa em cada camada, onde e como. Os limites de ambiente vêm da RNF03 e da RNF04, nos
[requisitos não funcionais](definicoes/requisitos-nao-funcionais.md).

## O que se testa em cada camada

Cada comportamento é testado uma vez, na camada mais baixa em que ele aparece inteiro.

| Camada | Tipo | O que se testa | Com o quê |
| --- | --- | --- | --- |
| Regras de negócio | unidade | cada RN, com os casos de borda | dados em memória, sem banco nem rede |
| Api | integração | rota, consultas, transações, migrações e formato de erro | `httptest` e SQLite temporário |
| Fontes | integração | leitura do formato de cada fonte, limites e falhas | servidor HTTP local com exemplos |
| IA e e-mail | integração | o que o app faz com cada resposta ou falha | dublê programável |
| Web | unidade | o que a pessoa vê e aciona em cada componente, e os serviços | Vitest, com as respostas da api simuladas |
| E2E | ponta a ponta | os fluxos principais, do navegador ao banco | Playwright no executável compilado |

**Unidade** roda só em memória. **Integração** passa por banco, HTTP, arquivo ou processo, sempre
locais e descartáveis.

O E2E prova que as partes funcionam juntas. Variações e casos de borda ficam nas camadas de baixo.

## Banco

O banco dos testes é SQLite em arquivo, como o de produção, numa pasta temporária do próprio teste
(`t.TempDir()`) e com as migrações reais. O banco não se troca por dublê, e um teste não depende dos
dados de outro.

O E2E sobe o executável com pasta de dados temporária e porta livre. Todo teste que lê a configuração
define a pasta de dados, para nunca cair na de produção.

## Serviços externos

A IA, as fontes e a caixa de e-mail são sempre simuladas:

- **Dublê programável**: o teste diz o que o serviço responde, inclusive erro, demora, limite de uso e
  resposta fora do formato. Ele entra pela mesma interface que o serviço real. No E2E, o executável roda
  com os dublês.
- **Exemplos de fontes e de e-mails**: escritos à mão no formato do serviço, com pessoas, empresas e
  links fictícios.
- **Nunca gravações**: a captura de uma resposta real pode guardar credenciais e dados pessoais.

## Como se escreve um teste

O nome é uma frase que diz o comportamento, sem citar função nem detalhe interno. O corpo se lê em três
partes, separadas por linha em branco: a situação, a ação e o resultado esperado. A preparação que
distrai vai para uma função auxiliar com nome claro. O mesmo comportamento com várias entradas vira uma
tabela de casos, cada um com nome.

O teste verifica o que se observa de fora: resposta, dado gravado, tela, log. A mensagem de falha diz o
que veio e o que era esperado.

## Citação da definição

Cada teste cita os itens (RN, RF, RNF) que verifica numa linha de comentário logo acima dele, só com os
identificadores, separados por vírgula. O formato é o mesmo na api, no web e no E2E:

```go
// RNF22
func TestDataEHoraSaoGravadasEmUTC(t *testing.T) {
```

```ts
// RN08, RF11
it('mostra a vaga eliminada com o motivo', () => {
```

Teste de detalhe técnico que nenhum item define fica sem citação.

`just definicoes-sem-teste` lista os itens que nenhum teste cita. Ele só informa: nem todo item se prova
com teste.

## O que não entra na suíte

- Teste que só prova que uma alteração foi feita: nome removido, arquivo que não existe mais, opção que
  sumiu. Pergunta de controle: que comportamento observável quebra se ele falhar? Se a resposta é só "o
  código antigo voltou", ele não entra.
- Teste de código gerado, de biblioteca ou do que o compilador e o lint já garantem.
- Teste que só repete a implementação, como conferir que uma função interna foi chamada.
