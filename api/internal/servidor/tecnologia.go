package servidor

import (
	"context"
	"fmt"
	"slices"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

// ondeUsada tem os ids das experiências e dos projetos em que a tecnologia foi usada.
type ondeUsada struct {
	experiencias, projetos []int64
}

func (a api) ListarTecnologias(
	ctx context.Context, _ contrato.ListarTecnologiasRequestObject,
) (contrato.ListarTecnologiasResponseObject, error) {
	var linhas []consultas.Tecnologia
	usos := map[int64]ondeUsada{}
	err := a.dados.Transacao(ctx, func(q *consultas.Queries) error {
		var err error
		if linhas, err = q.ListarTecnologias(ctx); err != nil {
			return fmt.Errorf("listar as tecnologias: %w", err)
		}
		return lerUsos(ctx, q, usos)
	})
	if err != nil {
		return nil, fmt.Errorf("ler as tecnologias: %w", err)
	}
	itens := make([]contrato.Tecnologia, 0, len(linhas))
	for i := range linhas {
		itens = append(itens, tecnologiaDoContrato(&linhas[i], usos[linhas[i].ID]))
	}
	return contrato.ListarTecnologias200JSONResponse(itens), nil
}

func (a api) CriarTecnologia(
	ctx context.Context, pedido contrato.CriarTecnologiaRequestObject,
) (contrato.CriarTecnologiaResponseObject, error) {
	dados, usada, err := validarTecnologia(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, comUsos((*consultas.Queries).CriarTecnologia, usada), consultas.CriarTecnologiaParams{
		Nome:  dados.Nome,
		Nivel: dados.Nivel,
		Uso:   dados.Uso,
		Ativo: ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarTecnologia201JSONResponse(tecnologiaDoContrato(&linha, usada)), nil
}

func (a api) EditarTecnologia(
	ctx context.Context, pedido contrato.EditarTecnologiaRequestObject,
) (contrato.EditarTecnologiaResponseObject, error) {
	dados, usada, err := validarTecnologia(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, comUsos((*consultas.Queries).EditarTecnologia, usada), dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarTecnologia200JSONResponse(tecnologiaDoContrato(&linha, usada)), nil
}

func (a api) RemoverTecnologia(
	ctx context.Context, pedido contrato.RemoverTecnologiaRequestObject,
) (contrato.RemoverTecnologiaResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverTecnologia, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverTecnologia204Response{}, nil
}

func validarTecnologia(dados *contrato.DadosDaTecnologia) (consultas.EditarTecnologiaParams, ondeUsada, error) {
	var v validacao
	validos := consultas.EditarTecnologiaParams{
		Nome:  v.obrigatorio("nome", dados.Nome),
		Nivel: *previsto(&v, "nível", &dados.Nivel),
		Uso:   *previsto(&v, "uso", &dados.Uso),
		Ativo: dados.Ativo,
	}
	return validos, ondeUsada{semRepetir(dados.Experiencias), semRepetir(dados.Projetos)}, v.erro()
}

func semRepetir(ids []int64) []int64 {
	return slices.Compact(slices.Sorted(slices.Values(ids)))
}

// comUsos grava, na mesma transação da tecnologia, onde ela foi usada.
func comUsos[P any](
	consulta func(*consultas.Queries, context.Context, P) (consultas.Tecnologia, error), usada ondeUsada,
) func(*consultas.Queries, context.Context, P) (consultas.Tecnologia, error) {
	return func(q *consultas.Queries, ctx context.Context, parametros P) (consultas.Tecnologia, error) {
		linha, err := consulta(q, ctx, parametros)
		if err != nil {
			return linha, err
		}
		return linha, gravarUsos(ctx, q, linha.ID, usada)
	}
}

func gravarUsos(ctx context.Context, q *consultas.Queries, tecnologia int64, usada ondeUsada) error {
	if err := q.DesligarExperienciasDaTecnologia(ctx, tecnologia); err != nil {
		return fmt.Errorf("desligar as experiências: %w", err)
	}
	if err := q.DesligarProjetosDaTecnologia(ctx, tecnologia); err != nil {
		return fmt.Errorf("desligar os projetos: %w", err)
	}
	for _, id := range usada.experiencias {
		err := q.LigarExperienciaATecnologia(ctx, consultas.LigarExperienciaATecnologiaParams{TecnologiaID: tecnologia, ExperienciaID: id})
		if err != nil {
			return fmt.Errorf("ligar a experiência: %w", err)
		}
	}
	for _, id := range usada.projetos {
		err := q.LigarProjetoATecnologia(ctx, consultas.LigarProjetoATecnologiaParams{TecnologiaID: tecnologia, ProjetoID: id})
		if err != nil {
			return fmt.Errorf("ligar o projeto: %w", err)
		}
	}
	return nil
}

// lerUsos preenche usos, pelo id da tecnologia.
func lerUsos(ctx context.Context, q *consultas.Queries, usos map[int64]ondeUsada) error {
	experiencias, err := q.ListarExperienciasDasTecnologias(ctx)
	if err != nil {
		return fmt.Errorf("listar as experiências das tecnologias: %w", err)
	}
	for _, uso := range experiencias {
		usada := usos[uso.TecnologiaID]
		usada.experiencias = append(usada.experiencias, uso.ExperienciaID)
		usos[uso.TecnologiaID] = usada
	}
	projetos, err := q.ListarProjetosDasTecnologias(ctx)
	if err != nil {
		return fmt.Errorf("listar os projetos das tecnologias: %w", err)
	}
	for _, uso := range projetos {
		usada := usos[uso.TecnologiaID]
		usada.projetos = append(usada.projetos, uso.ProjetoID)
		usos[uso.TecnologiaID] = usada
	}
	return nil
}

func tecnologiaDoContrato(linha *consultas.Tecnologia, usada ondeUsada) contrato.Tecnologia {
	return contrato.Tecnologia{
		Id:    linha.ID,
		Nome:  linha.Nome,
		Nivel: linha.Nivel,
		Uso:   linha.Uso,
		// O contrato exige as listas, e a nula sairia como null.
		Experiencias: append([]int64{}, usada.experiencias...),
		Projetos:     append([]int64{}, usada.projetos...),
		Ativo:        linha.Ativo,
	}
}
