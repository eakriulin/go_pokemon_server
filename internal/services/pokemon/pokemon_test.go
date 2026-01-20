package pokemon

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/eakriulin/go_pokemon_server/internal/services/cache"
	"github.com/eakriulin/go_pokemon_server/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockProvider struct {
	pokemon *types.Pokemon
	err     error
	calls   int64 // Use int64 for atomic operations
}

func (m *mockProvider) GetPokemon(name string) (*types.Pokemon, error) {
	atomic.AddInt64(&m.calls, 1)
	return m.pokemon, m.err
}

func (m *mockProvider) GetCalls() int {
	return int(atomic.LoadInt64(&m.calls))
}

type mockProviderWithMap struct {
	pokemonMap map[string]*types.Pokemon
	err        error
	callCounts map[string]*int64 // Track calls per pokemon name
	mu         sync.Mutex        // Protect callCounts map
}

func newMockProviderWithMap() *mockProviderWithMap {
	return &mockProviderWithMap{
		pokemonMap: make(map[string]*types.Pokemon),
		callCounts: make(map[string]*int64),
	}
}

func (m *mockProviderWithMap) GetPokemon(name string) (*types.Pokemon, error) {
	if m.err != nil {
		return nil, m.err
	}

	// Track calls per pokemon name
	m.mu.Lock()
	countPtr, exists := m.callCounts[name]
	if !exists {
		var count int64
		countPtr = &count
		m.callCounts[name] = countPtr
	}
	m.mu.Unlock()

	atomic.AddInt64(countPtr, 1)

	// Return pokemon from map
	m.mu.Lock()
	pokemon := m.pokemonMap[name]
	m.mu.Unlock()

	return pokemon, nil
}

func (m *mockProviderWithMap) GetCallsForName(name string) int {
	m.mu.Lock()
	countPtr, exists := m.callCounts[name]
	m.mu.Unlock()
	if !exists {
		return 0
	}
	return int(atomic.LoadInt64(countPtr))
}

func (m *mockProviderWithMap) SetPokemon(name string, pokemon *types.Pokemon) {
	m.mu.Lock()
	m.pokemonMap[name] = pokemon
	m.mu.Unlock()
}

type mockTranslator struct {
	translated string
	err        error
	calls      int64 // Use int64 for atomic operations
	lastMode   string
	mu         sync.Mutex // Protect lastMode
}

func (m *mockTranslator) Translate(text string, mode string) (string, error) {
	atomic.AddInt64(&m.calls, 1)
	m.mu.Lock()
	m.lastMode = mode
	m.mu.Unlock()
	return m.translated, m.err
}

func (m *mockTranslator) GetCalls() int {
	return int(atomic.LoadInt64(&m.calls))
}

func (m *mockTranslator) GetLastMode() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastMode
}

type mockTranslatorWithMap struct {
	translations map[string]string // Map from original text to translated text
	err          error
	callCounts   map[string]*int64 // Track calls per translation key
	mu           sync.Mutex        // Protect callCounts map
}

func newMockTranslatorWithMap() *mockTranslatorWithMap {
	return &mockTranslatorWithMap{
		translations: make(map[string]string),
		callCounts:   make(map[string]*int64),
	}
}

func (m *mockTranslatorWithMap) Translate(text string, mode string) (string, error) {
	if m.err != nil {
		return "", m.err
	}

	// Track calls per translation key (text + mode)
	key := fmt.Sprintf("%s:%s", text, mode)
	m.mu.Lock()
	countPtr, exists := m.callCounts[key]
	if !exists {
		var count int64
		countPtr = &count
		m.callCounts[key] = countPtr
	}
	m.mu.Unlock()

	atomic.AddInt64(countPtr, 1)

	// Return translation from map
	m.mu.Lock()
	translated, exists := m.translations[text]
	m.mu.Unlock()

	if !exists {
		return text, nil // Return original if no translation found
	}

	return translated, nil
}

func (m *mockTranslatorWithMap) GetCallsForKey(text, mode string) int {
	key := fmt.Sprintf("%s:%s", text, mode)
	m.mu.Lock()
	countPtr, exists := m.callCounts[key]
	m.mu.Unlock()
	if !exists {
		return 0
	}
	return int(atomic.LoadInt64(countPtr))
}

func (m *mockTranslatorWithMap) SetTranslation(original, translated string) {
	m.mu.Lock()
	m.translations[original] = translated
	m.mu.Unlock()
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
		assert.Equal(t, 1, provider.GetCalls())

		// Second call should use cache
		_, err = service.GetPokemon("pikachu")
		require.NoError(t, err)
		assert.Equal(t, 1, provider.GetCalls()) // Still 1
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

	t.Run("concurrent calls with same name", func(t *testing.T) {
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

		const numGoroutines = 10
		var wg sync.WaitGroup
		results := make([]*types.Pokemon, numGoroutines)
		errors := make([]error, numGoroutines)

		// Launch multiple goroutines calling GetPokemon with the same name
		for i := range numGoroutines {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				results[idx], errors[idx] = service.GetPokemon("pikachu")
			}(i)
		}

		// Wait for all goroutines to complete
		wg.Wait()

		// Verify supplier was called only once
		assert.Equal(t, 1, provider.GetCalls(), "Supplier should be called only once even with concurrent calls")

		// Verify all goroutines got the same result
		for i := 0; i < numGoroutines; i++ {
			require.NoError(t, errors[i], "Goroutine %d should not have error", i)
			require.NotNil(t, results[i], "Goroutine %d should get a pokemon", i)
			assert.Equal(t, "pikachu", results[i].Name, "Goroutine %d should get correct pokemon name", i)
			assert.Equal(t, "A cute mouse", results[i].Description, "Goroutine %d should get correct pokemon description", i)
		}

		// Verify all results are the same (same pointer or same values)
		firstResult := results[0]
		for i := 1; i < numGoroutines; i++ {
			assert.Equal(t, firstResult.Name, results[i].Name, "All goroutines should get the same pokemon name")
			assert.Equal(t, firstResult.Description, results[i].Description, "All goroutines should get the same pokemon description")
		}
	})

	t.Run("concurrent calls with different names", func(t *testing.T) {
		provider := newMockProviderWithMap()
		translator := &mockTranslator{}
		cacheService := cache.NewCacheService()

		// Set up different pokemon for different names
		pokemonNames := []string{"pikachu", "charizard", "bulbasaur", "squirtle", "charmander"}
		for _, name := range pokemonNames {
			provider.SetPokemon(name, &types.Pokemon{
				Name:        name,
				Description: fmt.Sprintf("Description for %s", name),
				Habitat:     "forest",
				IsLegendary: false,
			})
		}

		service := NewPokemonService(provider, translator, cacheService)

		const numGoroutinesPerPokemon = 10
		var wg sync.WaitGroup
		results := make(map[string][]*types.Pokemon)
		errors := make(map[string][]error)

		// Initialize result slices for each pokemon
		for _, name := range pokemonNames {
			results[name] = make([]*types.Pokemon, numGoroutinesPerPokemon)
			errors[name] = make([]error, numGoroutinesPerPokemon)
		}

		// Launch multiple goroutines for each pokemon name
		for _, name := range pokemonNames {
			for i := range numGoroutinesPerPokemon {
				wg.Add(1)
				go func(pokemonName string, idx int) {
					defer wg.Done()
					results[pokemonName][idx], errors[pokemonName][idx] = service.GetPokemon(pokemonName)
				}(name, i)
			}
		}

		// Wait for all goroutines to complete
		wg.Wait()

		// Verify each supplier was called only once per unique pokemon name
		for _, name := range pokemonNames {
			calls := provider.GetCallsForName(name)
			assert.Equal(t, 1, calls, "Supplier should be called only once for pokemon %s even with concurrent calls", name)
		}

		// Verify all goroutines got the correct result for their pokemon
		for _, name := range pokemonNames {
			// Get expected pokemon by making a single call (will be cached)
			expectedPokemon, err := service.GetPokemon(name)
			require.NoError(t, err, "Should be able to get pokemon %s", name)
			require.NotNil(t, expectedPokemon, "Expected pokemon %s should not be nil", name)

			for i := 0; i < numGoroutinesPerPokemon; i++ {
				require.NoError(t, errors[name][i], "Goroutine for %s[%d] should not have error", name, i)
				require.NotNil(t, results[name][i], "Goroutine for %s[%d] should get a pokemon", name, i)
				assert.Equal(t, expectedPokemon.Name, results[name][i].Name, "Goroutine for %s[%d] should get correct pokemon name", name, i)
				assert.Equal(t, expectedPokemon.Description, results[name][i].Description, "Goroutine for %s[%d] should get correct pokemon description", name, i)
			}

			// Verify all results for the same pokemon are identical
			firstResult := results[name][0]
			for i := 1; i < numGoroutinesPerPokemon; i++ {
				assert.Equal(t, firstResult.Name, results[name][i].Name, "All goroutines for %s should get the same pokemon name", name)
				assert.Equal(t, firstResult.Description, results[name][i].Description, "All goroutines for %s should get the same pokemon description", name)
			}
		}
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
		assert.Equal(t, "shakespeare", translator.GetLastMode())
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
		assert.Equal(t, "yoda", translator.GetLastMode())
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
		assert.Equal(t, 1, translator.GetCalls())

		// Second call should use cache
		_, err = service.GetTranslatedPokemon("pikachu")
		require.NoError(t, err)
		assert.Equal(t, 1, translator.GetCalls()) // Still 1
	})

	t.Run("concurrent calls with same name", func(t *testing.T) {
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

		const numGoroutines = 10
		var wg sync.WaitGroup
		results := make([]*types.Pokemon, numGoroutines)
		errors := make([]error, numGoroutines)

		// Launch multiple goroutines calling GetTranslatedPokemon with the same name
		for i := range numGoroutines {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				results[idx], errors[idx] = service.GetTranslatedPokemon("pikachu")
			}(i)
		}

		// Wait for all goroutines to complete
		wg.Wait()

		// Verify supplier was called only once (provider for base pokemon)
		assert.Equal(t, 1, provider.GetCalls(), "Provider should be called only once even with concurrent calls")

		// Verify translator was called only once
		assert.Equal(t, 1, translator.GetCalls(), "Translator should be called only once even with concurrent calls")

		// Verify all goroutines got the same result
		for i := 0; i < numGoroutines; i++ {
			require.NoError(t, errors[i], "Goroutine %d should not have error", i)
			require.NotNil(t, results[i], "Goroutine %d should get a pokemon", i)
			assert.Equal(t, "pikachu", results[i].Name, "Goroutine %d should get correct pokemon name", i)
			assert.Equal(t, "A cute mouse, verily!", results[i].Description, "Goroutine %d should get correct translated description", i)
		}

		// Verify all results are the same
		firstResult := results[0]
		for i := 1; i < numGoroutines; i++ {
			assert.Equal(t, firstResult.Name, results[i].Name, "All goroutines should get the same pokemon name")
			assert.Equal(t, firstResult.Description, results[i].Description, "All goroutines should get the same translated description")
		}
	})

	t.Run("concurrent calls with different names", func(t *testing.T) {
		provider := newMockProviderWithMap()
		translator := newMockTranslatorWithMap()
		cacheService := cache.NewCacheService()

		// Set up different pokemon for different names
		pokemonData := map[string]struct {
			pokemon      *types.Pokemon
			translated   string
			expectedMode string
		}{
			"pikachu": {
				pokemon: &types.Pokemon{
					Name:        "pikachu",
					Description: "A cute mouse",
					Habitat:     "forest",
					IsLegendary: false,
				},
				translated:   "A cute mouse, verily!",
				expectedMode: "shakespeare",
			},
			"charizard": {
				pokemon: &types.Pokemon{
					Name:        "charizard",
					Description: "A fire dragon",
					Habitat:     "mountain",
					IsLegendary: false,
				},
				translated:   "A fire dragon, verily!",
				expectedMode: "shakespeare",
			},
			"zubat": {
				pokemon: &types.Pokemon{
					Name:        "zubat",
					Description: "A bat pokemon",
					Habitat:     "cave",
					IsLegendary: false,
				},
				translated:   "A bat pokemon, it is!",
				expectedMode: "yoda",
			},
			"bulbasaur": {
				pokemon: &types.Pokemon{
					Name:        "bulbasaur",
					Description: "A grass pokemon",
					Habitat:     "grassland",
					IsLegendary: false,
				},
				translated:   "A grass pokemon, verily!",
				expectedMode: "shakespeare",
			},
			"squirtle": {
				pokemon: &types.Pokemon{
					Name:        "squirtle",
					Description: "A water pokemon",
					Habitat:     "waters-edge",
					IsLegendary: false,
				},
				translated:   "A water pokemon, verily!",
				expectedMode: "shakespeare",
			},
		}

		pokemonNames := make([]string, 0, len(pokemonData))
		for name, data := range pokemonData {
			provider.SetPokemon(name, data.pokemon)
			translator.SetTranslation(data.pokemon.Description, data.translated)
			pokemonNames = append(pokemonNames, name)
		}

		service := NewPokemonService(provider, translator, cacheService)

		const numGoroutinesPerPokemon = 10
		var wg sync.WaitGroup
		results := make(map[string][]*types.Pokemon)
		errors := make(map[string][]error)

		// Initialize result slices for each pokemon
		for _, name := range pokemonNames {
			results[name] = make([]*types.Pokemon, numGoroutinesPerPokemon)
			errors[name] = make([]error, numGoroutinesPerPokemon)
		}

		// Launch multiple goroutines for each pokemon name
		for _, name := range pokemonNames {
			for i := range numGoroutinesPerPokemon {
				wg.Add(1)
				go func(pokemonName string, idx int) {
					defer wg.Done()
					results[pokemonName][idx], errors[pokemonName][idx] = service.GetTranslatedPokemon(pokemonName)
				}(name, i)
			}
		}

		// Wait for all goroutines to complete
		wg.Wait()

		// Verify each provider was called only once per unique pokemon name
		for _, name := range pokemonNames {
			calls := provider.GetCallsForName(name)
			assert.Equal(t, 1, calls, "Provider should be called only once for pokemon %s even with concurrent calls", name)
		}

		// Verify each translator was called only once per unique pokemon (for the translated cache key)
		for _, name := range pokemonNames {
			data := pokemonData[name]
			calls := translator.GetCallsForKey(data.pokemon.Description, data.expectedMode)
			assert.Equal(t, 1, calls, "Translator should be called only once for pokemon %s even with concurrent calls", name)
		}

		// Verify all goroutines got the correct result for their pokemon
		for _, name := range pokemonNames {
			data := pokemonData[name]
			for i := 0; i < numGoroutinesPerPokemon; i++ {
				require.NoError(t, errors[name][i], "Goroutine for %s[%d] should not have error", name, i)
				require.NotNil(t, results[name][i], "Goroutine for %s[%d] should get a pokemon", name, i)
				assert.Equal(t, data.pokemon.Name, results[name][i].Name, "Goroutine for %s[%d] should get correct pokemon name", name, i)
				assert.Equal(t, data.translated, results[name][i].Description, "Goroutine for %s[%d] should get correct translated description", name, i)
			}

			// Verify all results for the same pokemon are identical
			firstResult := results[name][0]
			for i := 1; i < numGoroutinesPerPokemon; i++ {
				assert.Equal(t, firstResult.Name, results[name][i].Name, "All goroutines for %s should get the same pokemon name", name)
				assert.Equal(t, firstResult.Description, results[name][i].Description, "All goroutines for %s should get the same translated description", name)
			}
		}
	})
}
