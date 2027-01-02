package servidor

import (
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

const formatoDoMes = "2006-01"

// recusa é o erro que a pessoa pode corrigir: responde com o status e o detalhe, sem ir para o log.
type recusa struct {
	status  int
	detalhe string
}

func (r recusa) Error() string {
	return r.detalhe
}

// validacao junta o que há de errado num pedido, para a pessoa corrigir tudo de uma vez. As mensagens
// citam o campo, nunca o valor (RNF07).
type validacao struct {
	falhas []string
}

func (v *validacao) falhar(mensagem string) {
	v.falhas = append(v.falhas, mensagem)
}

func (v *validacao) erro() error {
	if len(v.falhas) == 0 {
		return nil
	}
	return recusa{http.StatusBadRequest, strings.Join(v.falhas, " ")}
}

func (v *validacao) obrigatorio(campo, valor string) string {
	limpo := strings.TrimSpace(valor)
	if limpo == "" {
		v.falhar("Preencha o campo " + campo + ".")
	}
	return limpo
}

// opcional trata o texto em branco como ausente.
func opcional(valor *string) *string {
	if valor == nil {
		return nil
	}
	limpo := strings.TrimSpace(*valor)
	if limpo == "" {
		return nil
	}
	return &limpo
}

func (v *validacao) email(valor *string) *string {
	limpo := opcional(valor)
	if limpo == nil {
		return nil
	}
	if lido, err := mail.ParseAddress(*limpo); err != nil || lido.Address != *limpo {
		v.falhar("O e-mail não é válido.")
	}
	return limpo
}

// link só aceita http e https: o web o abre com um clique, e "javascript:" rodaria código.
func (v *validacao) link(campo, valor string) string {
	limpo := strings.TrimSpace(valor)
	lido, err := url.Parse(limpo)
	if err != nil || (lido.Scheme != "http" && lido.Scheme != "https") || lido.Host == "" {
		v.falhar("O " + campo + " precisa ser um endereço completo, começando com http:// ou https://.")
	}
	return limpo
}

func (v *validacao) linkOpcional(valor *string) *string {
	limpo := opcional(valor)
	if limpo != nil {
		v.link("link", *limpo)
	}
	return limpo
}

// periodo confere os meses informados e a ordem entre eles. Ausente é em aberto.
func (v *validacao) periodo(inicio, fim *string) (inicioLimpo, fimLimpo *string) {
	inicioLimpo, fimLimpo = opcional(inicio), opcional(fim)
	inicioValido, fimValido := v.mes("O início", inicioLimpo), v.mes("O fim", fimLimpo)
	// Ano e mês ordenam como texto.
	if inicioValido && fimValido && *fimLimpo < *inicioLimpo {
		v.falhar("O fim não pode ser antes do início.")
	}
	return inicioLimpo, fimLimpo
}

// mes diz se há um mês válido; o ausente não é falha.
func (v *validacao) mes(campo string, valor *string) bool {
	if valor == nil {
		return false
	}
	if _, err := time.Parse(formatoDoMes, *valor); err != nil {
		v.falhar(campo + " precisa ter ano e mês, como em 2026-03.")
		return false
	}
	return true
}

func previsto[T interface{ Valid() bool }](v *validacao, campo string, valor *T) *T {
	if valor != nil && !(*valor).Valid() {
		v.falhar("O valor do campo " + campo + " não está entre os previstos.")
	}
	return valor
}
