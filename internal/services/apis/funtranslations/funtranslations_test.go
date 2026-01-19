package funtranslations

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

func TestTranslate(t *testing.T) {
	t.Run("Success cases", func(t *testing.T) {
		t.Run("Shakespeare translation", func(t *testing.T) {
			response := TranslateResponse{
				Success: &TranslateSuccess{Total: 1},
				Contents: &TranslateContents{
					Translated:  "Translated by Shakespeare!",
					Text:        "Original text",
					Translation: "shakespeare",
				},
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/translate/shakespeare", r.URL.Path)
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				var requestBody TranslateRequest
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)
				assert.Equal(t, response.Contents.Text, requestBody.Text)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate(response.Contents.Text, "shakespeare")

			require.Nil(t, err)
			assert.Equal(t, response.Contents.Translated, result)
		})

		t.Run("Yoda translation", func(t *testing.T) {
			response := TranslateResponse{
				Success: &TranslateSuccess{Total: 1},
				Contents: &TranslateContents{
					Translated:  "Translated by Yoda!",
					Text:        "Original text",
					Translation: "yoda",
				},
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/translate/yoda", r.URL.Path)
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				var requestBody TranslateRequest
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)
				assert.Equal(t, response.Contents.Text, requestBody.Text)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate(response.Contents.Text, "yoda")

			require.Nil(t, err)
			assert.Equal(t, response.Contents.Translated, result)
		})
	})

	t.Run("Edge cases", func(t *testing.T) {
		t.Run("Returns original text when translation is empty", func(t *testing.T) {
			response := TranslateResponse{
				Success: &TranslateSuccess{Total: 1},
				Contents: &TranslateContents{
					Translated:  "",
					Text:        "Original text",
					Translation: "yoda",
				},
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/translate/yoda", r.URL.Path)
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				var requestBody TranslateRequest
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)
				assert.Equal(t, response.Contents.Text, requestBody.Text)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate(response.Contents.Text, "yoda")

			require.Nil(t, err)
			assert.Equal(t, response.Contents.Text, result)
		})

		t.Run("Returns original text when content is missing", func(t *testing.T) {
			originalText := "Original text"

			response := TranslateResponse{
				Success: &TranslateSuccess{Total: 0},
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/translate/yoda", r.URL.Path)
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

				var requestBody TranslateRequest
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)
				assert.Equal(t, originalText, requestBody.Text)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate(originalText, "yoda")

			require.Nil(t, err)
			assert.Equal(t, originalText, result)
		})
	})

	t.Run("Error cases", func(t *testing.T) {
		t.Run("HTTP 400 Bad Request", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error": "Bad Request"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("HTTP 403 Forbidden", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`{"error": "Forbidden"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("HTTP 404 Not Found", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(`{"error": "Not Found"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("HTTP 500 Internal Server Error", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error": "Internal Server Error"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("HTTP 502 Bad Gateway", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
				w.Write([]byte(`{"error": "Bad Gateway"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("HTTP 503 Service Unavailable", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusServiceUnavailable)
				w.Write([]byte(`{"error": "Service Unavailable"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})

		t.Run("Invalid JSON response", func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{invalid json}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 1,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})
	})

	t.Run("Retry logic", func(t *testing.T) {
		t.Run("Retries on transient error and succeeds", func(t *testing.T) {
			attemptCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attemptCount++
				if attemptCount < 2 {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error": "Internal Server Error"}`))
					return
				}

				response := TranslateResponse{
					Success: &TranslateSuccess{Total: 1},
					Contents: &TranslateContents{
						Translated:  "Translated text",
						Text:        "Original text",
						Translation: "shakespeare",
					},
				}
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(response)
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 3,
			}

			result, err := service.Translate("Original text", "shakespeare")

			require.NoError(t, err)
			assert.Equal(t, "Translated text", result)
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

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: maxAttempts,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
			assert.Equal(t, maxAttempts, attemptCount)
		})

		t.Run("Does not retry on non-transient error", func(t *testing.T) {
			attemptCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attemptCount++
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`{"error": "Forbidden"}`))
			}))
			defer server.Close()

			service := &FunTranslationsService{
				client:      &http.Client{Timeout: constants.APITimeout},
				baseURL:     server.URL,
				maxAttempts: 3,
			}

			result, err := service.Translate("test text", "shakespeare")

			require.Error(t, err)
			assert.Equal(t, "", result)
			assert.Equal(t, 1, attemptCount, "should not retry on non-transient error")

			httpErr := errors.GetHTTPError(err)
			require.NotNil(t, httpErr)
			assert.Equal(t, http.StatusInternalServerError, httpErr.StatusCode)
		})
	})
}
