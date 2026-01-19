package main

import (
	"log"
	"net/http"
	"os"

	"github.com/eakriulin/go_pokemon_server/internal/controllers"
	"github.com/eakriulin/go_pokemon_server/internal/routers"
	"github.com/eakriulin/go_pokemon_server/internal/services/apis/funtranslations"
	"github.com/eakriulin/go_pokemon_server/internal/services/apis/pokeapi"
	"github.com/eakriulin/go_pokemon_server/internal/services/cache"
	"github.com/eakriulin/go_pokemon_server/internal/services/pokemon"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	pokeAPIService := pokeapi.NewPokeAPIService()
	funTranslationsService := funtranslations.NewFunTranslationsService()
	cacheService := cache.NewCacheService()
	pokemonService := pokemon.NewPokemonService(pokeAPIService, funTranslationsService, cacheService)

	pokemonController := controllers.NewPokemonController(pokemonService)
	pokemonRouter := routers.NewPokemonRouter(pokemonController)

	app := chi.NewRouter()

	app.Use(chiMiddleware.RequestID)
	app.Use(chiMiddleware.Logger)
	app.Use(chiMiddleware.Recoverer)

	app.Route(pokemonRouter.Path, pokemonRouter.AddRoutes)

	log.Printf("Server is running on port %s", port)
	if err := http.ListenAndServe(":"+port, app); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
