// Package web contiene las plantillas HTML de la interfaz gráfica.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:views
var content embed.FS

// Views retorna el sistema de archivos de plantillas enraizado en views/.
func Views() fs.FS {
	sub, err := fs.Sub(content, "views")
	if err != nil {
		panic(err)
	}
	return sub
}
