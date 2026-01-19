package pokeapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/eakriulin/go_pokemon_server/internal/constants"
	"github.com/eakriulin/go_pokemon_server/internal/errors"
	"github.com/eakriulin/go_pokemon_server/internal/services/apis"
	"github.com/eakriulin/go_pokemon_server/internal/types"
)

type NamedAPIResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type FlavorTextEntry struct {
	FlavorText string           `json:"flavor_text"`
	Language   NamedAPIResource `json:"language"`
}

type PokemonSpeciesResponse struct {
	Name              string             `json:"name"`
	FlavorTextEntries *[]FlavorTextEntry `json:"flavor_text_entries"`
	Habitat           *NamedAPIResource  `json:"habitat"`
	IsLegendary       bool               `json:"is_legendary"`
}

type PokeAPIService struct {
	client      *http.Client
	baseURL     string
	maxAttempts int
}

func NewPokeAPIService() *PokeAPIService {
	return &PokeAPIService{
		client:      &http.Client{Timeout: constants.APITimeout},
		baseURL:     "https://pokeapi.co/api/v2",
		maxAttempts: 3,
	}
}

func (s *PokeAPIService) GetPokemon(name string) (*types.Pokemon, error) {
	url := fmt.Sprintf("%s/pokemon-species/%s", s.baseURL, name)

	response, err := apis.WithRetry(s.maxAttempts, func() (*PokemonSpeciesResponse, error) {
		return s.doGetRequest(url)
	})

	if err != nil {
		if _, ok := err.(*apis.TransientServerError); ok {
			log.Printf("[FunTranslations] transient error: %v", err)
			return nil, errors.InternalServerError(constants.Default500ErrorMessage)
		}

		return nil, err
	}

	return s.mapResponse(response, name), nil
}

func (s *PokeAPIService) mapResponse(response *PokemonSpeciesResponse, defaultName string) *types.Pokemon {
	name := defaultName
	if response.Name != "" {
		name = response.Name
	}

	description := "Unknown"
	if response.FlavorTextEntries != nil {
		for _, entry := range *response.FlavorTextEntries {
			if entry.Language.Name == "en" {
				description = cleanDescription(entry.FlavorText)
				break
			}
		}
	}

	habitat := "unknown"
	if response.Habitat != nil {
		habitat = response.Habitat.Name
	}

	return &types.Pokemon{
		Name:        name,
		Description: description,
		Habitat:     habitat,
		IsLegendary: response.IsLegendary,
	}
}

func cleanDescription(text string) string {
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\f", " ")
	text = strings.ReplaceAll(text, "\r", " ")

	return text
}

func (s *PokeAPIService) doGetRequest(url string) (*PokemonSpeciesResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), constants.APITimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.NotFound("Pokemon not found")
	}

	if resp.StatusCode >= 500 {
		return nil, &apis.TransientServerError{StatusCode: resp.StatusCode}
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("[PokeAPI] request failed: %d", resp.StatusCode)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[PokeAPI] error reading response: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	var result PokemonSpeciesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[PokeAPI] failed unmarshaling response: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	return &result, nil
}
