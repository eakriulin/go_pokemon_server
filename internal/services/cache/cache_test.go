package cache

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheService_Set(t *testing.T) {
	t.Run("Set adds new item to cache", func(t *testing.T) {
		cache := NewCacheService()
		key := "test-key"
		value := "test-value"
		ttl := 5 * time.Minute

		cache.Set(key, value, ttl)

		require.Equal(t, 1, cache.GetSize(), "Cache should contain exactly one item")
	})

	t.Run("Set with different keys increases cache size", func(t *testing.T) {
		cache := NewCacheService()
		ttl := 5 * time.Minute

		cache.Set("key1", "value1", ttl)
		assert.Equal(t, 1, cache.GetSize(), "Cache should contain one item after first Set")

		cache.Set("key2", "value2", ttl)
		assert.Equal(t, 2, cache.GetSize(), "Cache should contain two items after second Set")

		cache.Set("key3", "value3", ttl)
		assert.Equal(t, 3, cache.GetSize(), "Cache should contain three items after third Set")
	})

	t.Run("Set overwrites existing key", func(t *testing.T) {
		cache := NewCacheService()
		key := "existing-key"
		ttl := 5 * time.Minute

		cache.Set(key, "old-value", ttl)
		require.Equal(t, 1, cache.GetSize(), "Cache should contain one item")

		cache.Set(key, "new-value", ttl)
		assert.Equal(t, 1, cache.GetSize(), "Cache size should remain one after overwriting")
	})

	t.Run("Set with zero TTL", func(t *testing.T) {
		cache := NewCacheService()
		key := "zero-ttl-key"
		value := "test-value"

		cache.Set(key, value, 0)
		assert.Equal(t, 1, cache.GetSize(), "Cache should contain item even with zero TTL")
	})
}

func TestCacheService_Set_Concurrent(t *testing.T) {
	t.Run("Concurrent Set with different keys", func(t *testing.T) {
		cache := NewCacheService()
		numGoroutines := 10
		ttl := 5 * time.Minute

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		// Each goroutine sets a unique key
		for i := range numGoroutines {
			go func(idx int) {
				defer wg.Done()
				key := fmt.Sprintf("key-%d", idx)
				value := fmt.Sprintf("value-%d", idx)
				cache.Set(key, value, ttl)
			}(i)
		}

		wg.Wait()

		assert.Equal(t, numGoroutines, cache.GetSize())
	})

	t.Run("Concurrent Set with same key", func(t *testing.T) {
		cache := NewCacheService()
		key := "shared-key"
		numGoroutines := 10
		ttl := 5 * time.Minute

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		// All goroutines set the same key with different values
		for i := range numGoroutines {
			go func(idx int) {
				defer wg.Done()
				value := fmt.Sprintf("value-%d", idx)
				cache.Set(key, value, ttl)
			}(i)
		}

		wg.Wait()

		// After concurrent writes, cache should still contain only one item
		assert.Equal(t, 1, cache.GetSize())
	})

	t.Run("Concurrent Set and GetSize", func(t *testing.T) {
		cache := NewCacheService()
		numGoroutines := 10
		ttl := 5 * time.Minute

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		// Concurrently set items and check size
		for i := range numGoroutines {
			go func(idx int) {
				defer wg.Done()
				key := fmt.Sprintf("key-%d", idx)
				value := fmt.Sprintf("value-%d", idx)
				cache.Set(key, value, ttl)
				// GetSize should be safe to call concurrently
				size := cache.GetSize()
				assert.GreaterOrEqual(t, size, 1, "Cache size should be at least 1")
				assert.LessOrEqual(t, size, numGoroutines, "Cache size should not exceed number of goroutines")
			}(i)
		}

		wg.Wait()

		assert.Equal(t, numGoroutines, cache.GetSize(), "Final cache size should match number of goroutines")
	})
}

func TestCacheService_Get(t *testing.T) {
	t.Run("Get with cache miss calls supplier", func(t *testing.T) {
		cache := NewCacheService()
		key := "miss-key"
		expectedValue := "supplied-value"
		ttl := 5 * time.Minute

		supplierCalled := false
		supplier := func() (any, error) {
			supplierCalled = true
			return expectedValue, nil
		}

		value, err := cache.Get(key, supplier, ttl)

		require.NoError(t, err)
		assert.Equal(t, expectedValue, value)
		assert.True(t, supplierCalled, "Supplier should be called on cache miss")
		assert.Equal(t, 1, cache.GetSize(), "Cache should contain the item after Get")
	})

	t.Run("Get with cache hit does not call supplier", func(t *testing.T) {
		cache := NewCacheService()
		key := "hit-key"
		expectedValue := "cached-value"
		ttl := 5 * time.Minute

		// First, set a value
		cache.Set(key, expectedValue, ttl)
		require.Equal(t, 1, cache.GetSize())

		// Then try to get it
		supplierCalled := false
		supplier := func() (any, error) {
			supplierCalled = true
			return "new-value", nil
		}

		value, err := cache.Get(key, supplier, ttl)

		require.NoError(t, err)
		assert.Equal(t, expectedValue, value, "Should return cached value")
		assert.False(t, supplierCalled, "Supplier should not be called on cache hit")
	})

	t.Run("Get with expired entry calls supplier", func(t *testing.T) {
		cache := NewCacheService()
		key := "expired-key"
		oldValue := "old-value"
		newValue := "new-value"
		ttl := 100 * time.Millisecond

		// Set a value with short TTL
		cache.Set(key, oldValue, ttl)
		require.Equal(t, 1, cache.GetSize())

		// Wait for expiration
		time.Sleep(ttl + 50*time.Millisecond)

		supplierCalled := false
		supplier := func() (any, error) {
			supplierCalled = true
			return newValue, nil
		}

		value, err := cache.Get(key, supplier, ttl)

		require.NoError(t, err)
		assert.Equal(t, newValue, value, "Should return new value after expiration")
		assert.True(t, supplierCalled, "Supplier should be called for expired entry")
	})

	t.Run("Get with supplier error returns error", func(t *testing.T) {
		cache := NewCacheService()
		key := "error-key"
		ttl := 5 * time.Minute
		expectedError := fmt.Errorf("supplier error")

		supplier := func() (any, error) {
			return nil, expectedError
		}

		value, err := cache.Get(key, supplier, ttl)

		assert.Error(t, err)
		assert.Equal(t, expectedError, err)
		assert.Nil(t, value)
		// Entry should still be created even on error
		assert.Equal(t, 1, cache.GetSize(), "Cache entry should be created even on supplier error")
	})

	t.Run("Get with zero TTL", func(t *testing.T) {
		cache := NewCacheService()
		key := "zero-ttl-key"
		expectedValue := "value"

		supplier := func() (any, error) {
			return expectedValue, nil
		}

		value, err := cache.Get(key, supplier, 0)

		require.NoError(t, err)
		assert.Equal(t, expectedValue, value)
		assert.Equal(t, 1, cache.GetSize())
	})

	t.Run("Get multiple different keys", func(t *testing.T) {
		cache := NewCacheService()
		ttl := 5 * time.Minute

		values := map[string]string{
			"key1": "value1",
			"key2": "value2",
			"key3": "value3",
		}

		for key, expectedValue := range values {
			supplier := func(v string) func() (any, error) {
				return func() (any, error) {
					return v, nil
				}
			}(expectedValue)

			value, err := cache.Get(key, supplier, ttl)
			require.NoError(t, err)
			assert.Equal(t, expectedValue, value)
		}

		assert.Equal(t, len(values), cache.GetSize(), "Cache should contain all keys")
	})
}

func TestCacheService_Get_Concurrent(t *testing.T) {
	t.Run("Concurrent Get with same key - no deadlock", func(t *testing.T) {
		cache := NewCacheService()
		key := "shared-key"
		expectedValue := "shared-value"
		ttl := 5 * time.Minute
		numGoroutines := 10

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		supplierCallCount := 0

		supplier := func() (any, error) {
			supplierCallCount++
			return expectedValue, nil
		}

		results := make([]any, numGoroutines)
		errors := make([]error, numGoroutines)

		// All goroutines try to get the same key concurrently
		for i := range numGoroutines {
			go func(idx int) {
				defer wg.Done()
				results[idx], errors[idx] = cache.Get(key, supplier, ttl)
			}(i)
		}

		// Use timeout to detect deadlocks
		done := make(chan bool)
		go func() {
			wg.Wait()
			done <- true
		}()

		select {
		case <-done:
			// All goroutines completed, no deadlock
		case <-time.After(5 * time.Second):
			t.Fatal("Test timed out - possible deadlock detected")
		}

		for i := range numGoroutines {
			require.NoError(t, errors[i])
			assert.Equal(t, expectedValue, results[i])
		}

		assert.Equal(t, 1, supplierCallCount)
		assert.Equal(t, 1, cache.GetSize())
	})

	t.Run("Concurrent Get with different keys - no deadlock", func(t *testing.T) {
		cache := NewCacheService()
		numGoroutines := 10
		ttl := 5 * time.Minute

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		supplierCallCount := 0

		results := make([]any, numGoroutines)
		errors := make([]error, numGoroutines)

		// Each goroutine gets a unique key
		for i := range numGoroutines {
			go func(idx int) {
				defer wg.Done()
				key := fmt.Sprintf("key-%d", idx)
				expectedValue := fmt.Sprintf("value-%d", idx)

				supplier := func() (any, error) {
					supplierCallCount++
					return expectedValue, nil
				}

				results[idx], errors[idx] = cache.Get(key, supplier, ttl)
			}(i)
		}

		// Use timeout to detect deadlocks
		done := make(chan bool)
		go func() {
			wg.Wait()
			done <- true
		}()

		select {
		case <-done:
			// All goroutines completed, no deadlock
		case <-time.After(5 * time.Second):
			t.Fatal("Test timed out - possible deadlock detected")
		}

		// Verify all results are correct
		for i := range numGoroutines {
			require.NoError(t, errors[i])
			expectedValue := fmt.Sprintf("value-%d", i)
			assert.Equal(t, expectedValue, results[i])
		}

		assert.Equal(t, numGoroutines, supplierCallCount)
		assert.Equal(t, numGoroutines, cache.GetSize())
	})

	t.Run("Concurrent Get and Set - no deadlock", func(t *testing.T) {
		cache := NewCacheService()
		numGoroutines := 10
		ttl := 5 * time.Minute

		var wg sync.WaitGroup
		wg.Add(numGoroutines * 2) // Get and Set operations

		// Mix of Get and Set operations
		for i := range numGoroutines {
			// Get operations
			go func(idx int) {
				defer wg.Done()
				key := fmt.Sprintf("key-%d", idx)
				supplier := func() (any, error) {
					return fmt.Sprintf("get-value-%d", idx), nil
				}
				_, _ = cache.Get(key, supplier, ttl)
			}(i)

			// Set operations
			go func(idx int) {
				defer wg.Done()
				key := fmt.Sprintf("key-%d", idx)
				value := fmt.Sprintf("set-value-%d", idx)
				cache.Set(key, value, ttl)
			}(i)
		}

		// Use timeout to detect deadlocks
		done := make(chan bool)
		go func() {
			wg.Wait()
			done <- true
		}()

		select {
		case <-done:
			// All goroutines completed, no deadlock
		case <-time.After(5 * time.Second):
			t.Fatal("Test timed out - possible deadlock detected")
		}

		size := cache.GetSize()
		assert.Equal(t, numGoroutines, size)
	})

	t.Run("Concurrent Get with supplier errors - no deadlock", func(t *testing.T) {
		cache := NewCacheService()
		key := "error-key"
		ttl := 5 * time.Minute
		numGoroutines := 10

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		errors := make([]error, numGoroutines)

		supplier := func() (any, error) {
			return nil, fmt.Errorf("supplier error")
		}

		// Multiple goroutines getting the same key with error supplier
		for i := range numGoroutines {
			go func(idx int) {
				defer wg.Done()
				_, errors[idx] = cache.Get(key, supplier, ttl)
			}(i)
		}

		// Use timeout to detect deadlocks
		done := make(chan bool)
		go func() {
			wg.Wait()
			done <- true
		}()

		select {
		case <-done:
			// All goroutines completed, no deadlock
		case <-time.After(5 * time.Second):
			t.Fatal("Test timed out - possible deadlock detected")
		}

		// Verify all got errors
		for i := range numGoroutines {
			assert.Error(t, errors[i])
		}

		assert.Equal(t, 1, cache.GetSize())
	})

	t.Run("Concurrent Get and GetSize - no deadlock", func(t *testing.T) {
		cache := NewCacheService()
		numGoroutines := 10
		ttl := 5 * time.Minute

		var wg sync.WaitGroup
		wg.Add(numGoroutines * 2) // Get and GetSize operations

		// Mix of Get and GetSize operations
		for i := range numGoroutines {
			// Get operations
			go func(idx int) {
				defer wg.Done()
				key := fmt.Sprintf("key-%d", idx)
				supplier := func() (any, error) {
					return fmt.Sprintf("value-%d", idx), nil
				}
				_, _ = cache.Get(key, supplier, ttl)
			}(i)

			// GetSize operations
			go func() {
				defer wg.Done()
				size := cache.GetSize()
				assert.GreaterOrEqual(t, size, 0)
			}()
		}

		// Use timeout to detect deadlocks
		done := make(chan bool)
		go func() {
			wg.Wait()
			done <- true
		}()

		select {
		case <-done:
			// All goroutines completed, no deadlock
		case <-time.After(5 * time.Second):
			t.Fatal("Test timed out - possible deadlock detected")
		}

		assert.Equal(t, numGoroutines, cache.GetSize())
	})
}
