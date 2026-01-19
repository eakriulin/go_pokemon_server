package controllers

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/eakriulin/go_pokemon_server/internal/errors"
	"github.com/eakriulin/go_pokemon_server/internal/types"
	"github.com/go-chi/chi/v5"
)

const maxNameLength = 50

var nameRegexp = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

type PokemonController struct {
	pokemonService types.PokemonService
}

func NewPokemonController(pokemonService types.PokemonService) *PokemonController {
	return &PokemonController{pokemonService: pokemonService}
}

func (c *PokemonController) GetPokemon(w http.ResponseWriter, r *http.Request) error {
	name := chi.URLParam(r, "name")

	if err := validatePokemonName(name); err != nil {
		return err
	}

	pokemon, err := c.pokemonService.GetPokemon(name)
	if err != nil {
		return err
	}

	return writeJson(w, http.StatusOK, pokemon)
}

func (c *PokemonController) GetTranslatedPokemon(w http.ResponseWriter, r *http.Request) error {
	name := chi.URLParam(r, "name")

	if err := validatePokemonName(name); err != nil {
		return err
	}

	pokemon, err := c.pokemonService.GetTranslatedPokemon(name)
	if err != nil {
		return err
	}

	return writeJson(w, http.StatusOK, pokemon)
}

func validatePokemonName(name string) error {
	if len(name) == 0 || len(name) > 50 {
		return errors.BadRequestf("Pokemon name should be a string between 1 and %d characters long", maxNameLength)
	}

	if !nameRegexp.MatchString(name) {
		return errors.BadRequest("Pokemon name must contain only alphanumeric characters")
	}

	return nil
}

func writeJson(w http.ResponseWriter, statusCode int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(data)
}
