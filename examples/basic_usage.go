package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Katznicho/marzpay-go/pkg/marzpay"
	"github.com/Katznicho/marzpay-go/pkg/errors"
)

func main() {
	// Initialize the client
	client := marzpay.NewClient(&marzpay.Config{
		APIKey:    getEnv("MARZPAY_API_KEY", "your_api_key"),
		APISecret: getEnv("MARZPAY_API_SECRET", "your_api_secret"),
	})

	fmt.Println("MarzPay Go SDK - Basic Usage Example")
	fmt.Println(strings.Repeat("=", 50))

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Test connection
	fmt.Println("\n1. Testing API connection...")
	connectionResult, err := client.TestConnection(ctx)
	if err != nil {
		fmt.Printf("❌ API connection failed: %v\n", err)
		return
	}

	if status, ok := connectionResult["status"].(string); ok && status == "success" {
		fmt.Println("✅ API connection successful!")
		if data, ok := connectionResult["data"].(map[string]interface{}); ok {
			if businessName, ok := data["business_name"].(string); ok {
				fmt.Printf("   Business: %s\n", businessName)
			}
		}
	} else {
		fmt.Printf("❌ API connection failed: %v\n", connectionResult)
		return
	}

	// Generate a reference
	reference := client.Collections.GenerateReference()
	fmt.Printf("\n2. Generated reference: %s\n", reference)

	// Collect money example
	fmt.Println("\n3. Collecting money from customer...")
	collectRequest := &marzpay.CollectMoneyRequest{
		Amount:      5000,
		PhoneNumber: "0759983853",
		Reference:   reference,
		Description: "Payment for services - Go SDK Demo",
	}

	result, err := client.Collections.CollectMoney(ctx, collectRequest)
	if err != nil {
		var marzPayErr *errors.Error
		if marzPayErr, ok := errors.GetMarzPayError(err); ok {
			fmt.Printf("❌ Error collecting money: %s\n", marzPayErr.Message)
			fmt.Printf("   Code: %s\n", marzPayErr.Code)
			fmt.Printf("   Status: %d\n", marzPayErr.Status)
		} else {
			fmt.Printf("❌ Error collecting money: %v\n", err)
		}
	} else {
		fmt.Println("✅ Money collection initiated successfully!")
		fmt.Printf("   Collection ID: %s\n", result.Data.CollectionID)
		fmt.Printf("   Status: %s\n", result.Data.Status)
		fmt.Printf("   Amount: %d UGX\n", result.Data.Amount)

		// Get collection details
		collectionID := result.Data.CollectionID
		fmt.Printf("\n4. Getting collection details for ID: %s\n", collectionID)

		collectionDetails, err := client.Collections.GetCollection(ctx, collectionID)
		if err != nil {
			fmt.Printf("❌ Error getting collection details: %v\n", err)
		} else {
			fmt.Println("✅ Collection details retrieved!")
			if data, ok := collectionDetails["data"].(map[string]interface{}); ok {
				if reference, ok := data["reference"].(string); ok {
					fmt.Printf("   Reference: %s\n", reference)
				}
				if phone, ok := data["phone_number"].(string); ok {
					fmt.Printf("   Phone: %s\n", phone)
				}
			}
		}
	}

	// Get available services
	fmt.Println("\n5. Getting available collection services...")
	services, err := client.Collections.GetServices(ctx)
	if err != nil {
		fmt.Printf("❌ Error getting services: %v\n", err)
	} else {
		fmt.Println("✅ Available services retrieved!")
		if data, ok := services["data"].(map[string]interface{}); ok {
			if servicesList, ok := data["services"].([]interface{}); ok {
				fmt.Printf("   Services: %d available\n", len(servicesList))
			}
		}
	}

	// Get SDK info
	fmt.Println("\n6. SDK Information:")
	info := client.GetInfo()
	fmt.Printf("   Name: %s\n", info["name"])
	fmt.Printf("   Version: %s\n", info["version"])
	fmt.Printf("   Base URL: %s\n", info["base_url"])
	if features, ok := info["features"].([]string); ok {
		fmt.Printf("   Features: %d available\n", len(features))
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
