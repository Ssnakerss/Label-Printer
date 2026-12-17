package server

import (
	"log"
	"net/http"
	"time"

	"label-printer/internal/config"
	"label-printer/internal/labels"
)

func (s *Server) handleForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.renderForm(w, http.StatusOK, config.Defaults(), "")
}

func (s *Server) handlePrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	if err := r.ParseForm(); err != nil {
		s.renderForm(
			w,
			http.StatusBadRequest,
			config.Defaults(),
			"Не удалось прочитать параметры формы.",
		)
		return
	}

	cfg, values, err := config.Parse(r)
	if err != nil {
		s.renderForm(w, http.StatusUnprocessableEntity, values, err.Error())
		return
	}

	built, err := labels.Build(cfg.Material, cfg.Quantity, cfg.Start, time.Now())
	if err != nil {
		log.Printf("Ошибка генерации этикеток: %v", err)
		s.renderForm(
			w,
			http.StatusInternalServerError,
			values,
			"Не удалось сформировать QR-код. Проверьте номер материала.",
		)
		return
	}

	data := newPrintView(cfg, built)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	if err := s.printTemplate.Execute(w, data); err != nil {
		log.Printf("Ошибка отображения страницы печати: %v", err)
	}
}

func (s *Server) renderForm(
	w http.ResponseWriter,
	status int,
	values config.Values,
	errorMessage string,
) {
	data := struct {
		Values config.Values
		Error  string
	}{
		Values: values,
		Error:  errorMessage,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	if err := s.formTemplate.Execute(w, data); err != nil {
		log.Printf("Ошибка отображения формы: %v", err)
	}
}
