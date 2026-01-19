package pokemon

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/eakriulin/go_pokemon_server/internal/constants"
	"github.com/eakriulin/go_pokemon_server/internal/errors"
	"github.com/eakriulin/go_pokemon_server/internal/types"
)

type PokemonService struct {
	pokemonProvider types.PokemonProvider
	translator      types.Translator
	cacheService    types.CacheService
	cacheTtl        time.Duration
}

func NewPokemonService(pokemonProvider types.PokemonProvider, translator types.Translator, cacheService types.CacheService) *PokemonService {
	return &PokemonService{
		pokemonProvider: pokemonProvider,
		translator:      translator,
		cacheService:    cacheService,
		cacheTtl:        1 * time.Hour,
	}
}

func (s *PokemonService) GetPokemon(name string) (*types.Pokemon, error) {
	standardizedName := strings.ToLower(name)

	key := fmt.Sprintf("pokemon:%s", standardizedName)

	supplier := func() (any, error) {
		return s.pokemonProvider.GetPokemon(standardizedName)
	}

	value, err := s.cacheService.Get(key, supplier, s.cacheTtl)
	if err != nil {
		return nil, err
	}

	pokemon, ok := value.(*types.Pokemon)
	if !ok {
		log.Printf("Cannot GetPokemon — unexpected cache value type %t", value)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	return pokemon, nil
}

func (s *PokemonService) GetTranslatedPokemon(name string) (*types.Pokemon, error) {
	standardizedName := strings.ToLower(name)

	key := fmt.Sprintf("pokemon:translated:%s", standardizedName)

	supplier := func() (any, error) {
		pokemon, err := s.GetPokemon(standardizedName)
		if err != nil {
			return nil, err
		}

		translatedDescription, err := s.translator.Translate(pokemon.Description, s.getTranslationMode(pokemon))
		if err != nil {
			log.Printf("Cannot translate, using original description: %v", err)
			translatedDescription = pokemon.Description
		}

		return &types.Pokemon{
			Name:        pokemon.Name,
			Description: translatedDescription,
			Habitat:     pokemon.Habitat,
			IsLegendary: pokemon.IsLegendary,
		}, nil
	}

	value, err := s.cacheService.Get(key, supplier, s.cacheTtl)
	if err != nil {
		return nil, err
	}

	pokemon, ok := value.(*types.Pokemon)
	if !ok {
		log.Printf("Cannot GetTranslatedPokemon — unexpected cache value type %t", value)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	return pokemon, nil
}

func (s *PokemonService) getTranslationMode(pokemon *types.Pokemon) string {
	switch pokemon.Habitat {
	case "cave":
		return "yoda"
	default:
		return "shakespeare"
	}
}
