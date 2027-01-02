package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarIdiomas(
	ctx context.Context, _ contrato.ListarIdiomasRequestObject,
) (contrato.ListarIdiomasResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarIdiomas, idiomaDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarIdiomas200JSONResponse(itens), nil
}

func (a api) CriarIdioma(
	ctx context.Context, pedido contrato.CriarIdiomaRequestObject,
) (contrato.CriarIdiomaResponseObject, error) {
	dados, err := validarIdioma(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarIdioma, consultas.CriarIdiomaParams{
		Nome:  dados.Nome,
		Nivel: dados.Nivel,
		Ativo: ativoAoCriar(dados.Ativo),
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarIdioma201JSONResponse(idiomaDoContrato(&linha)), nil
}

func (a api) EditarIdioma(
	ctx context.Context, pedido contrato.EditarIdiomaRequestObject,
) (contrato.EditarIdiomaResponseObject, error) {
	dados, err := validarIdioma(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarIdioma, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarIdioma200JSONResponse(idiomaDoContrato(&linha)), nil
}

func (a api) RemoverIdioma(
	ctx context.Context, pedido contrato.RemoverIdiomaRequestObject,
) (contrato.RemoverIdiomaResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverIdioma, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverIdioma204Response{}, nil
}

func validarIdioma(dados *contrato.DadosDoIdioma) (consultas.EditarIdiomaParams, error) {
	var v validacao
	validos := consultas.EditarIdiomaParams{
		Nome:  v.obrigatorio("nome", dados.Nome),
		Nivel: *previsto(&v, "nível", &dados.Nivel),
		Ativo: dados.Ativo,
	}
	return validos, v.erro()
}

func idiomaDoContrato(linha *consultas.Idioma) contrato.Idioma {
	return contrato.Idioma{
		Id:    linha.ID,
		Nome:  linha.Nome,
		Nivel: linha.Nivel,
		Ativo: linha.Ativo,
	}
}
