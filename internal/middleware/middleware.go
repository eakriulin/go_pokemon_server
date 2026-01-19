package middleware

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/eakriulin/go_pokemon_server/internal/constants"
	"github.com/eakriulin/go_pokemon_server/internal/errors"
)

func ValidateNoQueryOrBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.RawQuery) > 0 {
			writeError(w, errors.BadRequest("Query parameters are not allowed"))
			return
		}

		if r.ContentLength > 0 {
			writeError(w, errors.BadRequest("Request body is not allowed"))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func ErrorHandler(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		if err != nil {
			writeError(w, err)
		}
	}
}

func writeError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	httpErr := errors.GetHTTPError(err)
	if httpErr != nil {
		w.WriteHeader(httpErr.StatusCode)
		json.NewEncoder(w).Encode(httpErr)
		return
	}

	log.Printf("Unexpected error: %v", err)

	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(errors.InternalServerError(constants.Default500ErrorMessage))
}
