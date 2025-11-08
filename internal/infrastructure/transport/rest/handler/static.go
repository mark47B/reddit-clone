package handler

import (
	"net/http"
	"path/filepath"
)

type StaticHandler struct {
	pathToStatic      string
	pathToHTML        string
	FileServerHTML    func(http.ResponseWriter, *http.Request)
	StaticHTTPHandler http.Handler
}

func NewStaticHandler(path string) *StaticHandler {
	return &StaticHandler{
		pathToStatic: path,
		pathToHTML:   filepath.Join(path, "html"),
		FileServerHTML: func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, filepath.Join(path, "html"))
		},
		StaticHTTPHandler: http.FileServer(http.Dir(path)),
	}
}
