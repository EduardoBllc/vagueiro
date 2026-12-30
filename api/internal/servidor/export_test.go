package servidor

import (
	"log/slog"
	"net/http"
	"testing/fstest"

	"github.com/EduardoBllc/vagueiro/api/internal/contrato"
)

// NovoCom permite testar as rotas com uma implementação que falha.
func NovoCom(registro *slog.Logger, implementacao contrato.StrictServerInterface) http.Handler {
	return montar(registro, fstest.MapFS{}, implementacao)
}
