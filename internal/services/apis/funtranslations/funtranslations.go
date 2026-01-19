package funtranslations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/eakriulin/go_pokemon_server/internal/constants"
	"github.com/eakriulin/go_pokemon_server/internal/errors"
	"github.com/eakriulin/go_pokemon_server/internal/services/apis"
)

type TranslateRequest struct {
	Text string `json:"text"`
}

type TranslateSuccess struct {
	Total int `json:"total"`
}

type TranslateContents struct {
	Translated  string `json:"translated"`
	Text        string `json:"text"`
	Translation string `json:"translation"`
}

type TranslateResponse struct {
	Success  *TranslateSuccess  `json:"success"`
	Contents *TranslateContents `json:"contents"`
}

// Service implements the Translator interface using FunTranslations API.
type FunTranslationsService struct {
	client      *http.Client
	baseURL     string
	maxAttempts int
}

// New creates a new FunTranslations service.
func NewFunTranslationsService() *FunTranslationsService {
	return &FunTranslationsService{
		client:      &http.Client{Timeout: constants.APITimeout},
		baseURL:     "https://api.funtranslations.com",
		maxAttempts: 3,
	}
}

func (s *FunTranslationsService) Translate(text string, mode string) (string, error) {
	url := fmt.Sprintf("%s/translate/%s", s.baseURL, mode)
	requestData := TranslateRequest{Text: text}

	response, err := apis.WithRetry(s.maxAttempts, func() (*TranslateResponse, error) {
		return s.doPostRequest(url, &requestData)
	})

	if err != nil {
		if _, ok := err.(*apis.TransientServerError); ok {
			log.Printf("[FunTranslations] transient error: %v", err)
			return "", errors.InternalServerError(constants.Default500ErrorMessage)
		}

		return "", err
	}

	if response.Contents != nil && response.Contents.Translated != "" {
		return response.Contents.Translated, nil
	}

	return text, nil
}

func (s *FunTranslationsService) doPostRequest(url string, requestData any) (*TranslateResponse, error) {
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		log.Printf("[FunTranslations] error marshaling JSON: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	ctx, cancel := context.WithTimeout(context.Background(), constants.APITimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("[FunTranslations] error creating request: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := s.client.Do(req)
	if err != nil {
		log.Printf("[FunTranslations] error making request: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}
	defer res.Body.Close()

	if res.StatusCode >= 500 {
		return nil, &apis.TransientServerError{StatusCode: res.StatusCode}
	}

	if res.StatusCode != http.StatusOK {
		log.Printf("[FunTranslations] request failed: %d", res.StatusCode)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("[FunTranslations] error reading response: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	var result TranslateResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[FunTranslations] error unmarshaling response: %v", err)
		return nil, errors.InternalServerError(constants.Default500ErrorMessage)
	}

	return &result, nil
}
