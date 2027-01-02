package servidor

import (
	"context"

	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

func (a api) ListarRessalvas(
	ctx context.Context, _ contrato.ListarRessalvasRequestObject,
) (contrato.ListarRessalvasResponseObject, error) {
	itens, err := listarItens(ctx, a.dados, (*consultas.Queries).ListarRessalvas, ressalvaDoContrato)
	if err != nil {
		return nil, err
	}
	return contrato.ListarRessalvas200JSONResponse(itens), nil
}

func (a api) CriarRessalva(
	ctx context.Context, pedido contrato.CriarRessalvaRequestObject,
) (contrato.CriarRessalvaResponseObject, error) {
	dados, err := validarRessalva(pedido.Body)
	if err != nil {
		return nil, err
	}
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).CriarRessalva, consultas.CriarRessalvaParams{
		Texto:         dados.Texto,
		SobrePerfil:   dados.SobrePerfil,
		ExperienciaID: dados.ExperienciaID,
		ProjetoID:     dados.ProjetoID,
		RealizacaoID:  dados.RealizacaoID,
		FormacaoID:    dados.FormacaoID,
		CursoID:       dados.CursoID,
		IdiomaID:      dados.IdiomaID,
		TecnologiaID:  dados.TecnologiaID,
	})
	if err != nil {
		return nil, err
	}
	return contrato.CriarRessalva201JSONResponse(ressalvaDoContrato(&linha)), nil
}

func (a api) EditarRessalva(
	ctx context.Context, pedido contrato.EditarRessalvaRequestObject,
) (contrato.EditarRessalvaResponseObject, error) {
	dados, err := validarRessalva(pedido.Body)
	if err != nil {
		return nil, err
	}
	dados.ID = pedido.Id
	linha, err := gravarItem(ctx, a.dados, (*consultas.Queries).EditarRessalva, dados)
	if err != nil {
		return nil, err
	}
	return contrato.EditarRessalva200JSONResponse(ressalvaDoContrato(&linha)), nil
}

func (a api) RemoverRessalva(
	ctx context.Context, pedido contrato.RemoverRessalvaRequestObject,
) (contrato.RemoverRessalvaResponseObject, error) {
	if err := removerItem(ctx, a.dados, (*consultas.Queries).RemoverRessalva, pedido.Id); err != nil {
		return nil, err
	}
	return contrato.RemoverRessalva204Response{}, nil
}

func validarRessalva(dados *contrato.DadosDaRessalva) (consultas.EditarRessalvaParams, error) {
	var v validacao
	sobrePerfil := dados.SobrePerfil != nil && *dados.SobrePerfil
	itens := 0
	if sobrePerfil {
		itens++
	}
	for _, id := range []*int64{
		dados.ExperienciaId,
		dados.ProjetoId,
		dados.RealizacaoId,
		dados.FormacaoId,
		dados.CursoId,
		dados.IdiomaId,
		dados.TecnologiaId,
	} {
		if id != nil {
			itens++
		}
	}
	if itens > 1 {
		v.falhar("Ligue a ressalva a um item só, ou a nenhum, para valer para a base inteira.")
	}
	validos := consultas.EditarRessalvaParams{
		Texto:         v.obrigatorio("texto", dados.Texto),
		SobrePerfil:   sobrePerfil,
		ExperienciaID: dados.ExperienciaId,
		ProjetoID:     dados.ProjetoId,
		RealizacaoID:  dados.RealizacaoId,
		FormacaoID:    dados.FormacaoId,
		CursoID:       dados.CursoId,
		IdiomaID:      dados.IdiomaId,
		TecnologiaID:  dados.TecnologiaId,
	}
	return validos, v.erro()
}

func ressalvaDoContrato(linha *consultas.Ressalva) contrato.Ressalva {
	return contrato.Ressalva{
		Id:            linha.ID,
		Texto:         linha.Texto,
		SobrePerfil:   linha.SobrePerfil,
		ExperienciaId: linha.ExperienciaID,
		ProjetoId:     linha.ProjetoID,
		RealizacaoId:  linha.RealizacaoID,
		FormacaoId:    linha.FormacaoID,
		CursoId:       linha.CursoID,
		IdiomaId:      linha.IdiomaID,
		TecnologiaId:  linha.TecnologiaID,
	}
}
