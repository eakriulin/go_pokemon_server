package pokemon

import (
	"errors"
	"testing"

	"github.com/eakriulin/go_pokemon_server/internal/services/cache"
	"github.com/eakriulin/go_pokemon_server/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockProvider struct {
	pokemon *types.Pokemon
	err     error
	calls   int
}

func (m *mockProvider) GetPokemon(name string) (*types.Pokemon, error) {
	m.calls++
	return m.pokemon, m.err
}

type mockTranslator struct {
	translated string
	err        error
	calls      int
	lastMode   string
}

func (m *mockTranslator) Translate(text string, mode string) (string, error) {
	m.calls++
	m.lastMode = mode
	return m.translated, m.err
}

func TestPokemonService_GetPokemon(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		provider := &mockProvider{
			pokemon: &types.Pokemon{
				Name:        "pikachu",
				Description: "A cute mouse",
				Habitat:     "forest",
				IsLegendary: false,
			},
		}
		translator := &mockTranslator{}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		pokemon, err := service.GetPokemon("pikachu")

		require.NoError(t, err)
		assert.Equal(t, "pikachu", pokemon.Name)
		assert.Equal(t, "A cute mouse", pokemon.Description)
		assert.Equal(t, "forest", pokemon.Habitat)
		assert.False(t, pokemon.IsLegendary)
	})

	t.Run("uses cache", func(t *testing.T) {
		provider := &mockProvider{
			pokemon: &types.Pokemon{Name: "pikachu"},
		}
		translator := &mockTranslator{}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		// First call
		_, err := service.GetPokemon("pikachu")
		require.NoError(t, err)
		assert.Equal(t, 1, provider.calls)

		// Second call should use cache
		_, err = service.GetPokemon("pikachu")
		require.NoError(t, err)
		assert.Equal(t, 1, provider.calls) // Still 1
	})

	t.Run("provider error", func(t *testing.T) {
		provider := &mockProvider{
			err: errors.New("provider error"),
		}
		translator := &mockTranslator{}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		pokemon, err := service.GetPokemon("pikachu")

		assert.Nil(t, pokemon)
		require.Error(t, err)
	})
}

func TestPokemonService_GetTranslatedPokemon(t *testing.T) {
	t.Run("shakespeare translation", func(t *testing.T) {
		provider := &mockProvider{
			pokemon: &types.Pokemon{
				Name:        "pikachu",
				Description: "A cute mouse",
				Habitat:     "forest",
				IsLegendary: false,
			},
		}
		translator := &mockTranslator{
			translated: "A cute mouse, verily!",
		}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		pokemon, err := service.GetTranslatedPokemon("pikachu")

		require.NoError(t, err)
		assert.Equal(t, "A cute mouse, verily!", pokemon.Description)
		assert.Equal(t, "shakespeare", translator.lastMode)
	})

	t.Run("yoda translation for cave habitat", func(t *testing.T) {
		provider := &mockProvider{
			pokemon: &types.Pokemon{
				Name:        "zubat",
				Description: "A bat pokemon",
				Habitat:     "cave",
				IsLegendary: false,
			},
		}
		translator := &mockTranslator{
			translated: "A bat pokemon, it is!",
		}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		pokemon, err := service.GetTranslatedPokemon("zubat")

		require.NoError(t, err)
		assert.Equal(t, "A bat pokemon, it is!", pokemon.Description)
		assert.Equal(t, "yoda", translator.lastMode)
	})

	t.Run("fallback on translation error", func(t *testing.T) {
		provider := &mockProvider{
			pokemon: &types.Pokemon{
				Name:        "pikachu",
				Description: "Original description",
				Habitat:     "forest",
				IsLegendary: false,
			},
		}
		translator := &mockTranslator{
			err: errors.New("translation failed"),
		}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		pokemon, err := service.GetTranslatedPokemon("pikachu")

		require.NoError(t, err)
		assert.Equal(t, "Original description", pokemon.Description)
	})

	t.Run("uses cache", func(t *testing.T) {
		provider := &mockProvider{
			pokemon: &types.Pokemon{Name: "pikachu", Description: "desc"},
		}
		translator := &mockTranslator{
			translated: "translated",
		}
		cacheService := cache.NewCacheService()

		service := NewPokemonService(provider, translator, cacheService)

		// First call
		_, err := service.GetTranslatedPokemon("pikachu")
		require.NoError(t, err)
		assert.Equal(t, 1, translator.calls)

		// Second call should use cache
		_, err = service.GetTranslatedPokemon("pikachu")
		require.NoError(t, err)
		assert.Equal(t, 1, translator.calls) // Still 1
	})
}
