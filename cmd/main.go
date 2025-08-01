package main

import (
	"fmt"
	"time"
	"yaml-runner/internal/config"
	"yaml-runner/internal/service"
)

func printBox(name string, body string, duration time.Duration) {
	fmt.Println("==============================")
	fmt.Println("API:", name)
	fmt.Println("Time:", duration)
	fmt.Println("Response:")
	fmt.Println(body)
	fmt.Println("==============================")
	fmt.Println()
}

func main() {
	cfg := config.LoadConfig("config.yaml")
	for _, api := range cfg.APIs {
		body, duration, err := service.CallAPI(api)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		printBox(api.Name, body, duration)
	}
}
