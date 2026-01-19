package types

import (
	"net/http"
	"time"
)

type Pokemon struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Habitat     string `json:"habitat"`
	IsLegendary bool   `json:"isLegendary"`
}

type PokemonController interface {
	GetPokemon(w http.ResponseWriter, r *http.Request) error
	GetTranslatedPokemon(w http.ResponseWriter, r *http.Request) error
}

type PokemonService interface {
	GetPokemon(name string) (*Pokemon, error)
	GetTranslatedPokemon(name string) (*Pokemon, error)
}

type PokemonProvider interface {
	GetPokemon(name string) (*Pokemon, error)
}

type Translator interface {
	Translate(text string, mode string) (string, error)
}

type CacheService interface {
	Get(key string, supplier func() (any, error), ttl time.Duration) (any, error)
	Set(key string, value any, ttl time.Duration)
	GetSize() int
}
