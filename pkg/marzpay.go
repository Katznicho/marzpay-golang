package marzpay

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/Katznicho/marzpay-go/pkg/collections"
	"github.com/Katznicho/marzpay-go/pkg/disbursements"
	"github.com/Katznicho/marzpay-go/pkg/accounts"
	"github.com/Katznicho/marzpay-go/pkg/balance"
	"github.com/Katznicho/marzpay-go/pkg/transactions"
	"github.com/Katznicho/marzpay-go/pkg/services"
	"github.com/Katznicho/marzpay-go/pkg/webhooks"
	"github.com/Katznicho/marzpay-go/pkg/phoneverification"
	"github.com/Katznicho/marzpay-go/pkg/utils"
	"github.com/Katznicho/marzpay-go/pkg/errors"
)

// Config represents the MarzPay client configuration
type Config struct {
	APIKey    string
	APISecret string
	BaseURL   string
	Timeout   time.Duration
}

// Client represents the main MarzPay client
type Client struct {
	config            *Config
	httpClient        *http.Client
	Collections       *collections.API
	Disbursements     *disbursements.API
	Accounts          *accounts.API
	Balance           *balance.API
	Transactions      *transactions.API
	Services          *services.API
	Webhooks          *webhooks.API
	PhoneVerification *phoneverification.API
	Utils             *utils.Utils
}

// NewClient creates a new MarzPay client with the given configuration
func NewClient(config *Config) *Client {
	if config.APIKey == "" || config.APISecret == "" {
		panic("API credentials are required")
	}

	// Set defaults
	if config.BaseURL == "" {
		config.BaseURL = "https://wallet.wearemarz.com/api/v1"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	// Create HTTP client
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	client := &Client{
		config:     config,
		httpClient: httpClient,
	}

	// Initialize API modules
	client.Collections = collections.New(client)
	client.Disbursements = disbursements.New(client)
	client.Accounts = accounts.New(client)
	client.Balance = balance.New(client)
	client.Transactions = transactions.New(client)
	client.Services = services.New(client)
	client.Webhooks = webhooks.New(client)
	client.PhoneVerification = phoneverification.New(client)
	client.Utils = utils.New()

	return client
}

// SetCredentials updates the API credentials at runtime
func (c *Client) SetCredentials(apiKey, apiSecret string) error {
	if apiKey == "" || apiSecret == "" {
		return errors.New("both API key and secret are required", "MISSING_CREDENTIALS", 400)
	}

	c.config.APIKey = apiKey
	c.config.APISecret = apiSecret
	return nil
}

// GetAuthHeader returns the authorization header value
func (c *Client) GetAuthHeader() string {
	credentials := fmt.Sprintf("%s:%s", c.config.APIKey, c.config.APISecret)
	return "Basic " + utils.Base64Encode(credentials)
}

// GetConfig returns the client configuration
func (c *Client) GetConfig() *Config {
	return c.config
}

// GetHTTPClient returns the HTTP client
func (c *Client) GetHTTPClient() *http.Client {
	return c.httpClient
}

// GetInfo returns SDK information
func (c *Client) GetInfo() map[string]interface{} {
	return map[string]interface{}{
		"name":        "MarzPay Go SDK",
		"version":     "1.0.0",
		"description": "Official Go SDK for MarzPay - Mobile Money Payment Platform for Uganda",
		"base_url":    c.config.BaseURL,
		"features": []string{
			"Collections API",
			"Disbursements API",
			"Accounts API",
			"Balance API",
			"Transactions API",
			"Services API",
			"Webhooks API",
			"Phone Verification API",
			"Phone Number Utilities",
			"General Utilities",
			"Error Handling",
			"Context Support",
		},
	}
}

// TestConnection tests the API connection
func (c *Client) TestConnection(ctx context.Context) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.config.BaseURL+"/account", nil)
	if err != nil {
		return nil, errors.New("failed to create request", "REQUEST_FAILED", 0)
	}

	req.Header.Set("Authorization", c.GetAuthHeader())
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errors.New("network request failed", "NETWORK_ERROR", 0)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return map[string]interface{}{
			"status":  "error",
			"message": "API connection failed",
			"error":   fmt.Sprintf("HTTP %d", resp.StatusCode),
		}, nil
	}

	return map[string]interface{}{
		"status":  "success",
		"message": "API connection successful",
	}, nil
}


