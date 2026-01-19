package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	appErrors "github.com/eakriulin/go_pokemon_server/internal/errors"
	"github.com/eakriulin/go_pokemon_server/internal/middleware"
	"github.com/eakriulin/go_pokemon_server/internal/types"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock service
type mockPokemonService struct {
	pokemon *types.Pokemon
	err     error
}

func (m *mockPokemonService) GetPokemon(name string) (*types.Pokemon, error) {
	return m.pokemon, m.err
}

func (m *mockPokemonService) GetTranslatedPokemon(name string) (*types.Pokemon, error) {
	return m.pokemon, m.err
}

func setupRouter(service types.PokemonService) *chi.Mux {
	controller := NewPokemonController(service)
	r := chi.NewRouter()
	r.Route("/pokemon", func(r chi.Router) {
		r.Use(middleware.ValidateNoQueryOrBody)
		r.Get("/{name}", middleware.ErrorHandler(controller.GetPokemon))
		r.Get("/translated/{name}", middleware.ErrorHandler(controller.GetTranslatedPokemon))
	})
	return r
}

func TestGetPokemon(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		service := &mockPokemonService{
			pokemon: &types.Pokemon{
				Name:        "pikachu",
				Description: "A cute mouse",
				Habitat:     "forest",
				IsLegendary: false,
			},
		}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/pikachu", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var result types.Pokemon
		err := json.NewDecoder(rec.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, "pikachu", result.Name)
		assert.Equal(t, "A cute mouse", result.Description)
		assert.Equal(t, "forest", result.Habitat)
		assert.False(t, result.IsLegendary)
	})

	t.Run("NotFound", func(t *testing.T) {
		service := &mockPokemonService{
			err: appErrors.NotFound("Pokemon not found"),
		}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/nonexistent", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)

		var result appErrors.HTTPError
		err := json.NewDecoder(rec.Body).Decode(&result)
		require.NoError(t, err)
		assert.Equal(t, "Pokemon not found", result.Message)
	})

	t.Run("InvalidName_TooLong", func(t *testing.T) {
		service := &mockPokemonService{}
		router := setupRouter(service)

		longName := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" // 53 chars
		req := httptest.NewRequest(http.MethodGet, "/pokemon/"+longName, nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("InvalidName_SpecialChars", func(t *testing.T) {
		service := &mockPokemonService{}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/pikachu!", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("RejectsQueryParams", func(t *testing.T) {
		service := &mockPokemonService{}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/pikachu?foo=bar", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("InternalError", func(t *testing.T) {
		service := &mockPokemonService{
			err: errors.New("unexpected error"),
		}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/pikachu", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestGetTranslatedPokemon(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		service := &mockPokemonService{
			pokemon: &types.Pokemon{
				Name:        "pikachu",
				Description: "Translated description",
				Habitat:     "forest",
				IsLegendary: false,
			},
		}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/translated/pikachu", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)

		var result types.Pokemon
		err := json.NewDecoder(rec.Body).Decode(&result)
		require.NoError(t, err)
		assert.Equal(t, "Translated description", result.Description)
	})

	t.Run("NotFound", func(t *testing.T) {
		service := &mockPokemonService{
			err: appErrors.NotFound("Pokemon not found"),
		}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/translated/nonexistent", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("InvalidName_TooLong", func(t *testing.T) {
		service := &mockPokemonService{}
		router := setupRouter(service)

		longName := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" // 53 chars
		req := httptest.NewRequest(http.MethodGet, "/pokemon/translated/"+longName, nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("InvalidName_SpecialChars", func(t *testing.T) {
		service := &mockPokemonService{}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/translated/pikachu!", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("RejectsQueryParams", func(t *testing.T) {
		service := &mockPokemonService{}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/translated/pikachu?foo=bar", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("InternalError", func(t *testing.T) {
		service := &mockPokemonService{
			err: errors.New("unexpected error"),
		}
		router := setupRouter(service)

		req := httptest.NewRequest(http.MethodGet, "/pokemon/translated/pikachu", nil)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestValidatePokemonName(t *testing.T) {
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"pikachu", false},
		{"Pikachu", false},
		{"pikachu123", false},
		{"", true},
		{"pikachu!", true},
		{"pikachu-dash", true},
		{"pikachu_underscore", true},
		{string(make([]byte, 51)), true}, // Too long
	}

	for _, tt := range tests {
		err := validatePokemonName(tt.name)
		if tt.wantErr {
			assert.Error(t, err, "expected error for name: %s", tt.name)
		} else {
			assert.NoError(t, err, "expected no error for name: %s", tt.name)
		}
	}
}
