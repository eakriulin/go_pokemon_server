package routers

import (
	"github.com/eakriulin/go_pokemon_server/internal/middleware"
	"github.com/eakriulin/go_pokemon_server/internal/types"
	"github.com/go-chi/chi/v5"
)

type PokemonRouter struct {
	Path       string
	controller types.PokemonController
}

func NewPokemonRouter(controller types.PokemonController) *PokemonRouter {
	return &PokemonRouter{Path: "/pokemon", controller: controller}
}

func (p *PokemonRouter) AddRoutes(r chi.Router) {
	r.Get("/translated/{name}", middleware.ErrorHandler(p.controller.GetTranslatedPokemon))
	r.Get("/{name}", middleware.ErrorHandler(p.controller.GetPokemon))
}
