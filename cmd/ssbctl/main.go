// Package main provides the Simple Service Bus CLI tool.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/htunn/simple-service-bus/pkg/message"
)

const (
	defaultAddr = "http://localhost:8080"
	version     = "0.1.0"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "publish":
		publishCmd()
	case "health":
		healthCmd()
	case "version":
		versionCmd()
	case "help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func publishCmd() {
	fs := flag.NewFlagSet("publish", flag.ExitOnError)
	addr := fs.String("addr", defaultAddr, "SSB server address")
	topic := fs.String("topic", "default", "Topic name")
	data := fs.String("data", "", "Message data (JSON)")
	subject := fs.String("subject", "", "Message subject")

	fs.Parse(os.Args[2:])

	if *data == "" {
		fmt.Println("Error: -data is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(*data), &payload); err != nil {
		fmt.Printf("Error parsing data as JSON: %v\n", err)
		os.Exit(1)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("Error marshaling data: %v\n", err)
		os.Exit(1)
	}

	msg := message.Message{
		ID:          fmt.Sprintf("msg-%d", time.Now().UnixNano()),
		Body:        body,
		ContentType: "application/json",
		Headers:     make(map[string]string),
		Timestamp:   time.Now(),
		Metadata:    make(map[string]interface{}),
	}

	if *subject != "" {
		msg.Headers["subject"] = *subject
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		fmt.Printf("Error marshaling message: %v\n", err)
		os.Exit(1)
	}

	url := fmt.Sprintf("%s/publish/%s", *addr, *topic)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(msgBytes))
	if err != nil {
		fmt.Printf("Error sending message: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		os.Exit(1)
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Error: %s (status: %d)\n", string(responseBody), resp.StatusCode)
		os.Exit(1)
	}

	fmt.Printf("Message published successfully to topic '%s'\n", *topic)
}

func healthCmd() {
	fs := flag.NewFlagSet("health", flag.ExitOnError)
	addr := fs.String("addr", defaultAddr, "SSB server address")

	fs.Parse(os.Args[2:])

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", *addr+"/health", nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		os.Exit(1)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("Health check failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Println("Service is healthy ✓")
	} else {
		fmt.Printf("Service is unhealthy (status: %d)\n", resp.StatusCode)
		os.Exit(1)
	}
}

func versionCmd() {
	fmt.Printf("ssbctl version %s\n", version)
}

func printUsage() {
	fmt.Println(`ssbctl - Simple Service Bus CLI

Usage:
  ssbctl <command> [options]

Commands:
  publish   Publish a message to a topic
  health    Check service health
  version   Show version information
  help      Show this help message

Examples:
  # Publish a message
  ssbctl publish -topic orders -data '{"order_id": "123", "status": "pending"}'

  # Check health
  ssbctl health -addr http://localhost:8080

  # Show version
  ssbctl version`)
}
