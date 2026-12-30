package servidor

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const (
	paginaDoWeb = "index.html"
	raizDaAPI   = "/api"
	rotasDoWeb  = "GET /"
)

// novoSite serve os arquivos do web e entrega a página às rotas do Angular, que não são arquivos.
func novoSite(e erros, arquivos fs.FS) http.Handler {
	estaticos := http.FileServerFS(arquivos)
	rotas := http.NewServeMux()
	rotas.HandleFunc(rotasDoWeb, func(w http.ResponseWriter, r *http.Request) {
		nome := strings.TrimPrefix(r.URL.Path, "/")
		rotaDoAngular := path.Ext(nome) == ""
		if rotaDoAngular {
			nome = paginaDoWeb
		}
		if info, err := fs.Stat(arquivos, nome); err != nil || info.IsDir() {
			e.responder(w, r, http.StatusNotFound, detalheRotaInexistente)
			return
		}
		if rotaDoAngular {
			http.ServeFileFS(w, r, arquivos, paginaDoWeb)
			return
		}
		estaticos.ServeHTTP(w, r)
	})
	return comErroDeRota(e, rotas)
}

// separar fica fora do ServeMux, que responderia 405, e não 404, a um POST em rota inexistente da api.
func separar(rotasDaAPI, site http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == raizDaAPI || strings.HasPrefix(r.URL.Path, raizDaAPI+"/") {
			rotasDaAPI.ServeHTTP(w, r)
			return
		}
		site.ServeHTTP(w, r)
	})
}
