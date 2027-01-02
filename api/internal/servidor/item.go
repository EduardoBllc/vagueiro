package servidor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/EduardoBllc/vagueiro/api/internal/banco"
	"github.com/EduardoBllc/vagueiro/api/internal/banco/consultas"
)

const (
	detalheItemInexistente    = "Este item não existe mais na base."
	detalheVinculoInexistente = "Um dos itens escolhidos para ligar não existe mais na base."
	detalheNomeRepetido       = "Já existe um item com este nome na base, ativo ou inativo."
	detalheItemComLigados     = "Há projetos ou realizações ligados a este item. Remova-os ou ligue-os a outro antes, ou inative este item."
)

func listarItens[L, T any](
	ctx context.Context, dados *banco.Banco,
	consulta func(*consultas.Queries, context.Context) ([]L, error), converter func(*L) T,
) ([]T, error) {
	itens := []T{}
	err := dados.Transacao(ctx, func(q *consultas.Queries) error {
		linhas, err := consulta(q, ctx)
		for i := range linhas {
			itens = append(itens, converter(&linhas[i]))
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("listar os itens: %w", err)
	}
	return itens, nil
}

// gravarItem cria ou edita um item.
func gravarItem[P, L any](
	ctx context.Context, dados *banco.Banco,
	consulta func(*consultas.Queries, context.Context, P) (L, error), parametros P,
) (L, error) {
	linha, err := executar(ctx, dados, consulta, parametros)
	if errors.Is(err, banco.ErrVinculo) {
		return linha, recusa{http.StatusBadRequest, detalheVinculoInexistente}
	}
	if errors.Is(err, banco.ErrRepetido) {
		return linha, recusa{http.StatusConflict, detalheNomeRepetido}
	}
	return linha, err
}

func removerItem(
	ctx context.Context, dados *banco.Banco,
	consulta func(*consultas.Queries, context.Context, int64) (int64, error), id int64,
) error {
	_, err := executar(ctx, dados, consulta, id)
	if errors.Is(err, banco.ErrVinculo) {
		return recusa{http.StatusConflict, detalheItemComLigados}
	}
	return err
}

func executar[P, L any](
	ctx context.Context, dados *banco.Banco,
	consulta func(*consultas.Queries, context.Context, P) (L, error), parametros P,
) (L, error) {
	var linha L
	err := dados.Transacao(ctx, func(q *consultas.Queries) error {
		var err error
		linha, err = consulta(q, ctx, parametros)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		return linha, recusa{http.StatusNotFound, detalheItemInexistente}
	}
	if err != nil {
		return linha, fmt.Errorf("gravar o item: %w", err)
	}
	return linha, nil
}

// ativoAoCriar aplica o padrão do contrato: o item novo nasce ativo.
func ativoAoCriar(pedido *bool) bool {
	return pedido == nil || *pedido
}
