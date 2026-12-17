// Package server — HTTP-сервер, отображающий форму печати и страницу этикеток.
package server

import (
	"embed"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

// Server маршрутизирует запросы и отображает страницы.
type Server struct {
	formTemplate  *template.Template
	printTemplate *template.Template
}

// New загружает шаблоны из встроенной файловой системы.
func New() *Server {
	return &Server{
		formTemplate:  template.Must(template.ParseFS(templateFS, "templates/form.html")),
		printTemplate: template.Must(template.ParseFS(templateFS, "templates/print.html")),
	}
}

// Handler возвращает HTTP-обработчик с маршрутами приложения.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleForm)
	mux.HandleFunc("/print", s.handlePrint)
	return mux
}
