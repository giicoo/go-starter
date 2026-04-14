package handler

import (
	_ "github.com/giicoo/go-starter/docs"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func Router(templateHandler *TemplateHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/ping", Ping)

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"), // Относительный путь — залог успеха
	))

	return r
}
