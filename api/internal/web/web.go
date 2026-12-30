// Package web embute o build do web no executável.
package web

import (
	"embed"
	"fmt"
	"io/fs"
)

const pastaDoBuild = "dist"

//go:embed all:dist
var build embed.FS

// Arquivos devolve o build do web, vazio quando o executável foi compilado sem ele.
func Arquivos() (fs.FS, error) {
	arquivos, err := fs.Sub(build, pastaDoBuild)
	if err != nil {
		return nil, fmt.Errorf("abrir o web embutido: %w", err)
	}
	return arquivos, nil
}
