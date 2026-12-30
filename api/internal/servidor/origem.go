package servidor

import (
	"net/http"
	"net/url"
)

const (
	esquemaLocal  = "http://"
	enderecoLocal = "127.0.0.1"
	nomeLocal     = "localhost"
)

// comOrigemLocal recusa o que outro site manda pelo navegador da pessoa (RNF05).
func comOrigemLocal(e erros, proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostLocal(r) || !mesmaOrigem(r) {
			e.responder(w, r, http.StatusForbidden, detalheOrigemRecusada)
			return
		}
		proximo.ServeHTTP(w, r)
	})
}

// hostLocal barra o domínio de fora que passa a apontar para 127.0.0.1 (DNS rebinding). A porta não
// importa: o domínio já o denuncia.
func hostLocal(r *http.Request) bool {
	nome := (&url.URL{Host: r.Host}).Hostname()
	return nome == enderecoLocal || nome == nomeLocal
}

func mesmaOrigem(r *http.Request) bool {
	origens := r.Header.Values("Origin")
	return len(origens) == 0 || (len(origens) == 1 && origens[0] == esquemaLocal+r.Host)
}
