package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/phuyalgaurav/htmlserver_go/internals/app"
)

func NewRouter(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	return r
}
