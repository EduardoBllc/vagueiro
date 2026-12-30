// Package consultas tem as consultas geradas pelo sqlc e os tipos que elas usam.
package consultas

// SituacaoBusca é a etapa em que uma busca está.
type SituacaoBusca string

// Situações aceitas pela tabela busca.
const (
	SituacaoBuscaEmAndamento  SituacaoBusca = "em_andamento"
	SituacaoBuscaConcluida    SituacaoBusca = "concluida"
	SituacaoBuscaInterrompida SituacaoBusca = "interrompida"
)
