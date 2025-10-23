# MarzPay Go SDK

Official Go SDK for MarzPay - Mobile Money Payment Platform for Uganda.

## Features

- 🚀 **Complete API Coverage** - Collections, Disbursements, Accounts, Balance, Transactions, Services, Webhooks, and Phone Verification
- 🔧 **Error Handling** - Comprehensive error handling with custom error types
- 📱 **Phone Number Utilities** - Built-in phone number validation and formatting
- 🔗 **Webhook Support** - Easy webhook handling and validation
- 🧪 **Testing** - Full test coverage with testify
- 📚 **Documentation** - Comprehensive documentation and examples
- ⚡ **Performance** - High-performance HTTP client with context support

## Installation

```bash
go get github.com/Katznicho/marzpay-go
```

## Quick Start

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/Katznicho/marzpay-go"
)

func main() {
    client := marzpay.NewClient(&marzpay.Config{
        APIKey:    "your_api_key",
        APISecret: "your_api_secret",
    })

    // Collect money from customer
    result, err := client.Collections.CollectMoney(context.Background(), &marzpay.CollectMoneyRequest{
        Amount:      5000,
        PhoneNumber: "0759983853",
        Reference:   client.Collections.GenerateReference(),
        Description: "Payment for services",
    })
    
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Collection ID: %s\n", result.Data.CollectionID)
}
```

## API Reference

### Collections API

```go
// Collect money
result, err := client.Collections.CollectMoney(ctx, &marzpay.CollectMoneyRequest{
    Amount:      10000,
    PhoneNumber: "0759983853",
    Reference:   "unique-reference-id",
    Description: "Payment for services",
})

// Get collection details
collection, err := client.Collections.GetCollection(ctx, "collection-id")

// Get available services
services, err := client.Collections.GetServices(ctx)
```

### Disbursements API

```go
// Send money
result, err := client.Disbursements.SendMoney(ctx, &marzpay.SendMoneyRequest{
    Amount:      5000,
    PhoneNumber: "0759983853",
    Reference:   "unique-reference-id",
    Description: "Refund payment",
})

// Get disbursement details
disbursement, err := client.Disbursements.GetDisbursement(ctx, "disbursement-id")
```

### Webhooks

```go
// Handle webhook
webhook, err := client.Webhooks.HandleWebhook(ctx, requestBody)

if err == nil && webhook.IsValid() {
    // Process the webhook
    transactionID := webhook.GetTransactionID()
    status := webhook.GetStatus()
}
```

## Configuration

```go
config := &marzpay.Config{
    APIKey:    "your_api_key",
    APISecret: "your_api_secret",
    BaseURL:   "https://wallet.wearemarz.com/api/v1", // optional
    Timeout:   30 * time.Second,                       // optional
}

client := marzpay.NewClient(config)
```

## Error Handling

```go
result, err := client.Collections.CollectMoney(ctx, request)
if err != nil {
    var marzPayErr *marzpay.Error
    if errors.As(err, &marzPayErr) {
        fmt.Printf("Error Code: %s\n", marzPayErr.Code)
        fmt.Printf("HTTP Status: %d\n", marzPayErr.Status)
        fmt.Printf("Message: %s\n", marzPayErr.Message)
    }
}
```

## Context Support

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

result, err := client.Collections.CollectMoney(ctx, request)
```

## Testing

```bash
go test ./...
go test -v ./...
go test -race ./...
```

## 🗺️ Roadmap

### Version 1.1.0 (Q1 2024)
- [ ] **Enhanced API Coverage**
  - Complete Balance API implementation
  - Full Transactions API support
  - Services API for provider management
  - Phone Verification API integration

- [ ] **Performance Optimizations**
  - HTTP connection pooling and reuse
  - Request/response compression
  - Concurrent request handling
  - Memory usage optimizations

- [ ] **Advanced Error Handling**
  - Detailed error codes and messages
  - Retry mechanisms with exponential backoff
  - Circuit breaker pattern implementation
  - Structured error logging

### Version 1.2.0 (Q2 2024)
- [ ] **Developer Experience**
  - Fluent API configuration
  - Enhanced Go modules support
  - Improved documentation and examples
  - Code generation for API models

- [ ] **Advanced Features**
  - Webhook signature verification
  - Automatic retry with jitter
  - Request/response middleware
  - Metrics and telemetry support

- [ ] **Testing & Quality**
  - Comprehensive unit test coverage
  - Integration test suite
  - Performance benchmarking
  - Security audit and compliance

### Version 2.0.0 (Q3 2024)
- [ ] **Enterprise Features**
  - Multi-tenant support
  - Advanced caching strategies
  - Rate limiting and throttling
  - Audit logging and compliance

- [ ] **Cloud Integration**
  - AWS Lambda support
  - Google Cloud Functions compatibility
  - Container orchestration support
  - Kubernetes deployment guides

- [ ] **Advanced HTTP Features**
  - HTTP/2 support
  - Request/response streaming
  - Advanced timeout handling
  - Custom transport configuration

### Version 2.1.0 (Q4 2024)
- [ ] **Mobile & IoT Support**
  - Mobile-optimized configurations
  - IoT device integration
  - Offline capability support
  - Battery-efficient operations

- [ ] **Analytics & Monitoring**
  - Transaction analytics
  - Performance monitoring
  - Business intelligence integration
  - Real-time dashboards

### Future Considerations
- [ ] **Microservices Architecture**
  - Service mesh integration
  - Distributed tracing
  - Circuit breaker patterns
  - Load balancing strategies

- [ ] **Advanced Security**
  - OAuth 2.0 integration
  - JWT token support
  - Encryption at rest
  - Security scanning and compliance

- [ ] **Internationalization**
  - Multi-language support
  - Localized error messages
  - Regional compliance features
  - Currency and locale handling

## Contributing

We welcome contributions! Please see our [Contributing Guidelines](CONTRIBUTING.md) for details.

### Development Setup
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

### Areas for Contribution
- **API Coverage**: Implement missing API endpoints
- **Documentation**: Improve examples and guides
- **Testing**: Add unit and integration tests
- **Performance**: Optimize HTTP requests and memory usage
- **Examples**: Create real-world usage examples
- **Go Modules**: Enhance module structure and dependencies

## License

MIT License. See [LICENSE](LICENSE) for details.

## Support

- Documentation: [https://docs.marzpay.com](https://docs.marzpay.com)
- Issues: [https://github.com/Katznicho/marzpay-go/issues](https://github.com/Katznicho/marzpay-go/issues)
- Email: dev@wearemarz.com


