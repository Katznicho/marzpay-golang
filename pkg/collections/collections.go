package collections

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/Katznicho/marzpay-go/pkg/errors"
	"github.com/google/uuid"
)

// API represents the Collections API
type API struct {
	client interface {
		GetConfig() interface{}
		GetHTTPClient() *http.Client
		GetAuthHeader() string
	}
}

// New creates a new Collections API instance
func New(client interface {
	GetConfig() interface{}
	GetHTTPClient() *http.Client
	GetAuthHeader() string
}) *API {
	return &API{client: client}
}

// CollectMoneyRequest represents the request for collecting money
type CollectMoneyRequest struct {
	Amount      int    `json:"amount"`
	PhoneNumber string `json:"phone_number"`
	Reference   string `json:"reference"`
	Description string `json:"description,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
	Country     string `json:"country,omitempty"`
}

// CollectMoneyResponse represents the response from collect money
type CollectMoneyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		CollectionID string `json:"collection_id"`
		Status       string `json:"status"`
		Amount       int    `json:"amount"`
		PhoneNumber  string `json:"phone_number"`
		Reference    string `json:"reference"`
		Description  string `json:"description"`
		CreatedAt    string `json:"created_at"`
	} `json:"data"`
}

// CollectMoney collects money from a customer via mobile money
func (a *API) CollectMoney(ctx context.Context, req *CollectMoneyRequest) (*CollectMoneyResponse, error) {
	if err := a.validateCollectMoneyRequest(req); err != nil {
		return nil, err
	}

	// Format phone number
	req.PhoneNumber = a.formatPhoneNumber(req.PhoneNumber)

	// Set defaults
	if req.Country == "" {
		req.Country = "UG"
	}

	// Make API request
	resp, err := a.makeRequest(ctx, "POST", "/collections", req)
	if err != nil {
		return nil, err
	}

	var result CollectMoneyResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, errors.New("failed to parse response", "PARSE_ERROR", 0)
	}

	return &result, nil
}

// GetCollection retrieves collection details by ID
func (a *API) GetCollection(ctx context.Context, collectionID string) (map[string]interface{}, error) {
	if collectionID == "" {
		return nil, errors.ValidationError("collection ID is required", nil)
	}

	resp, err := a.makeRequest(ctx, "GET", fmt.Sprintf("/collections/%s", collectionID), nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, errors.New("failed to parse response", "PARSE_ERROR", 0)
	}

	return result, nil
}

// GetCollections retrieves all collections with optional filters
func (a *API) GetCollections(ctx context.Context, filters map[string]interface{}) (map[string]interface{}, error) {
	endpoint := "/collections"
	if len(filters) > 0 {
		var queryParams []string
		for key, value := range filters {
			queryParams = append(queryParams, fmt.Sprintf("%s=%v", key, value))
		}
		if len(queryParams) > 0 {
			endpoint += "?" + strings.Join(queryParams, "&")
		}
	}

	resp, err := a.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, errors.New("failed to parse response", "PARSE_ERROR", 0)
	}

	return result, nil
}

// GetServices retrieves available collection services
func (a *API) GetServices(ctx context.Context) (map[string]interface{}, error) {
	resp, err := a.makeRequest(ctx, "GET", "/collections/services", nil)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, errors.New("failed to parse response", "PARSE_ERROR", 0)
	}

	return result, nil
}

// GenerateReference generates a unique UUID4 reference
func (a *API) GenerateReference() string {
	return uuid.New().String()
}

// validateCollectMoneyRequest validates the collect money request
func (a *API) validateCollectMoneyRequest(req *CollectMoneyRequest) error {
	var validationErrors []string

	// Validate amount
	if req.Amount < 500 {
		validationErrors = append(validationErrors, "amount must be at least 500 UGX")
	}
	if req.Amount > 10000000 {
		validationErrors = append(validationErrors, "amount must not exceed 10,000,000 UGX")
	}

	// Validate phone number
	if req.PhoneNumber == "" {
		validationErrors = append(validationErrors, "phone number is required")
	}

	// Validate reference
	if req.Reference == "" {
		validationErrors = append(validationErrors, "reference is required")
	}

	if len(validationErrors) > 0 {
		details := map[string]interface{}{
			"validation_errors": validationErrors,
		}
		return errors.ValidationError("validation failed", details)
	}

	return nil
}

// formatPhoneNumber formats phone number for API
func (a *API) formatPhoneNumber(phoneNumber string) string {
	// Remove any non-digit characters
	re := regexp.MustCompile(`[^0-9]`)
	phoneNumber = re.ReplaceAllString(phoneNumber, "")

	// Add country code if not present
	if !strings.HasPrefix(phoneNumber, "256") {
		if strings.HasPrefix(phoneNumber, "0") {
			phoneNumber = "256" + phoneNumber[1:]
		} else {
			phoneNumber = "256" + phoneNumber
		}
	}

	return phoneNumber
}

// makeRequest makes an HTTP request to the API
func (a *API) makeRequest(ctx context.Context, method, endpoint string, body interface{}) ([]byte, error) {
	config := a.client.GetConfig().(struct {
		BaseURL string
	})
	httpClient := a.client.GetHTTPClient()

	url := config.BaseURL + endpoint

	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return nil, errors.New("failed to marshal request body", "MARSHAL_ERROR", 0)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, errors.New("failed to create request", "REQUEST_FAILED", 0)
	}

	req.Header.Set("Authorization", a.client.GetAuthHeader())
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, errors.NetworkError("network request failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errorResp map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err == nil {
			message := fmt.Sprintf("API request failed: %v", errorResp)
			code := "API_ERROR"
			if errorCode, ok := errorResp["code"].(string); ok {
				code = errorCode
			}
			return nil, errors.FromResponse(message, code, resp.StatusCode)
		}
		return nil, errors.New("API request failed", "API_ERROR", resp.StatusCode)
	}

	var result []byte
	if _, err := resp.Body.Read(result); err != nil {
		return nil, errors.New("failed to read response body", "READ_ERROR", 0)
	}

	return result, nil
}


