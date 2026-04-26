package presentation

import (
	"embed"
	"net/http"
)

//go:embed docs
var docsFS embed.FS

func docsHandler() http.Handler {
	return http.FileServer(http.FS(docsFS))
}
