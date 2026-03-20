package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("E-Commerce Microservices Platform")
	fmt.Println("==================================")
	fmt.Println()
	fmt.Println("Available services:")
	fmt.Println("  product-service       - go run ./services/product-service/cmd")
	fmt.Println("  order-service         - go run ./services/order-service/cmd")
	fmt.Println("  notification-service  - go run ./services/notification-service/cmd")
	fmt.Println("  api-gateway           - go run ./services/api-gateway/cmd")
	fmt.Println()
	fmt.Println("Or use docker-compose:")
	fmt.Println("  make docker-up")
	fmt.Println()
	fmt.Println("Run 'make help' for all available commands.")
	os.Exit(0)
}
