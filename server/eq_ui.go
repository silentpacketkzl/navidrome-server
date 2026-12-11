package server

import (
	_ "embed"
	"net/http"
	"path"

	"github.com/navidrome/navidrome/conf"
)

//go:embed eq_ui.html
var eqWebUIHTML []byte

func (s *Server) mountEQWebUI() {
	eqPath := path.Join(conf.Server().BasePath, "/eq")
	s.router.Get(eqPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(eqWebUIHTML)
	})
}
