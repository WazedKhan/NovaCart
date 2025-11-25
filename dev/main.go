package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	service := flag.String("service", "", "service to run (example: user-service)")
	flag.Parse()

	if *service == "" {
		fmt.Println("❌ No service specified.")
		fmt.Println("Usage: go run ./dev --service=user-service")
		os.Exit(1)
	}

	servicePath := fmt.Sprintf("./services/%s/cmd/main.go", *service)

	fmt.Printf("🚀 Starting %s...\n", *service)

	cmd := exec.Command("go", "run", servicePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Printf("❌ Failed to run %s: %v\n", *service, err)
		os.Exit(1)
	}

}
