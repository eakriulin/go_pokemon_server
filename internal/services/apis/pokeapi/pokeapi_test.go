package pokeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eakriulin/go_pokemon_server/internal/constants"
	"github.com/eakriulin/go_pokemon_server/internal/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPokemon(t *testing.T) {
	t.Run("Success cases", func(t *testing.T) {
		t.Run("Returns correct mapped response", func(t *testing.T) {
			flavorTextEntries := []FlavorTextEntry{
				{
					FlavorText: "It can\ngenerate\felectrical\rpower.",
					Language: NamedAPIResource{
						Name: "en",
						URL:  "https://pokeapi.co/api/v2/language/9/",
					},
				},
			}

			response := PokemonSpeciesResponse{
				Name:              "pikachu",
				FlavorTextEntries: &flavorTextEntries,
				Habitat: &NamedAPIResource{
					Name: "forest",
					URL:  "https://pokeapi.co/api/v2/pokemon-habitat/2/",
				},
				IsLegendary: false,
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/pokemon-species/pikachu", r.URL.Path)
				assert.Equal(t, http.MethodGet, r.Method)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pikachu")

			require.NoError(t, err)
			assert.Equal(t, "pikachu", result.Name)
			assert.Equal(t, "It can generate electrical power.", result.Description)
			assert.Equal(t, "forest", result.Habitat)
			assert.Equal(t, false, result.IsLegendary)
		})

		t.Run("Returns default values when fields are missing", func(t *testing.T) {
			response := PokemonSpeciesResponse{
				Name:              "",
				FlavorTextEntries: nil,
				Habitat:           nil,
				IsLegendary:       false,
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/pokemon-species/unknown-pokemon", r.URL.Path)
				assert.Equal(t, http.MethodGet, r.Method)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("unknown-pokemon")

			require.NoError(t, err)
			assert.Equal(t, "unknown-pokemon", result.Name)
			assert.Equal(t, "Unknown", result.Description)
			assert.Equal(t, "unknown", result.Habitat)
			assert.Equal(t, false, result.IsLegendary)
		})

		t.Run("Returns default description when no English flavor text", func(t *testing.T) {
			flavorTextEntries := []FlavorTextEntry{
				{
					FlavorText: "Pokemon description in French",
					Language: NamedAPIResource{
						Name: "fr",
						URL:  "https://pokeapi.co/api/v2/language/5/",
					},
				},
				{
					FlavorText: "Pokemon description in Spanish",
					Language: NamedAPIResource{
						Name: "es",
						URL:  "https://pokeapi.co/api/v2/language/7/",
					},
				},
			}

			response := PokemonSpeciesResponse{
				Name:              "pokemon",
				FlavorTextEntries: &flavorTextEntries,
				Habitat:           nil,
				IsLegendary:       false,
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/pokemon-species/pokemon", r.URL.Path)
				assert.Equal(t, http.MethodGet, r.Method)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.NoError(t, err)
			assert.Equal(t, "pokemon", result.Name)
			assert.Equal(t, "Unknown", result.Description)
			assert.Equal(t, "unknown", result.Habitat)
			assert.Equal(t, false, result.IsLegendary)
		})
	})

	t.Run("HTTP error cases", func(t *testing.T) {
		t.Run("Returns NotFound on 404", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"error": "Not Found"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("nonexistent")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusNotFound, httpErr.StatusCode)
			assert.Equal(t, "Pokemon not found", httpErr.Message)
		})

		t.Run("Returns error on 400 Bad Request", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error": "Bad Request"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("Returns error on 403 Forbidden", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`{"error": "Forbidden"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("Returns error on 500 Internal Server Error", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error": "Internal Server Error"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("Returns error on 502 Bad Gateway", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
				w.Write([]byte(`{"error": "Bad Gateway"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("Returns error on 503 Service Unavailable", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusServiceUnavailable)
				w.Write([]byte(`{"error": "Service Unavailable"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})
	})

	t.Run("Invalid response cases", func(t *testing.T) {
		t.Run("Returns error on invalid JSON response", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{invalid json}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})
	})

	t.Run("Retry logic", func(t *testing.T) {
		t.Run("Retries on transient error and succeeds", func(t *testing.T) {
			attemptCount := 0
			flavorTextEntries := []FlavorTextEntry{
				{
					FlavorText: "A legendary Pokemon",
					Language: NamedAPIResource{
						Name: "en",
						URL:  "https://pokeapi.co/api/v2/language/9/",
					},
				},
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attemptCount++
				if attemptCount < 2 {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error": "Internal Server Error"}`))
					return
				}

				response := PokemonSpeciesResponse{
					Name:              "mewtwo",
					FlavorTextEntries: &flavorTextEntries,
					Habitat: &NamedAPIResource{
						Name: "rare",
						URL:  "https://pokeapi.co/api/v2/pokemon-habitat/5/",
					},
					IsLegendary: true,
				}
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 3,
			}

			result, err := service.GetPokemon("mewtwo")

			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, "mewtwo", result.Name)
			assert.Equal(t, "A legendary Pokemon", result.Description)
			assert.Equal(t, "rare", result.Habitat)
			assert.Equal(t, true, result.IsLegendary)
			assert.Equal(t, 2, attemptCount)
		})

		t.Run("Retries on transient error and fails after max attempts", func(t *testing.T) {
			attemptCount := 0
			maxAttempts := 3
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attemptCount++
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error": "Internal Server Error"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: maxAttempts,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
			assert.Equal(t, maxAttempts, attemptCount)
		})

		t.Run("Does not retry on non-transient error", func(t *testing.T) {
			attemptCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attemptCount++
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error": "Bad Request"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 3,
			}

			result, err := service.GetPokemon("pokemon")

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, 1, attemptCount)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("Does not retry on 404 NotFound", func(t *testing.T) {
			attemptCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attemptCount++
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"error": "Not Found"}`))
			}))
			defer server.Close()

			service := &PokeAPIService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 3,
			}

			result, err := service.GetPokemon("nonexistent")

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, 1, attemptCount)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusNotFound, httpErr.StatusCode)
		})
	})
}
