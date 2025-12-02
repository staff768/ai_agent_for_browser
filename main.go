package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"AI_Agent_Test_Task/agent"
	"AI_Agent_Test_Task/browser"
)

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable is not set")
	}

	ctx := context.Background()

	fmt.Println("🤖 AI Browser Agent Started")
	fmt.Println("Browser: Google Chrome (your installed version)")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  • /restart - Close browser and start fresh")
	fmt.Println("  • exit - Quit the program")
	fmt.Println()
	fmt.Println("Type your task and press Enter:\n")

	var browserManager *browser.BrowserManager
	var agentInstance *agent.Agent

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "exit" {
			fmt.Println("Goodbye!")
			if browserManager != nil {
				browserManager.Close()
			}
			break
		}

		// Check for browser restart commands
		if strings.HasPrefix(input, "/restart") || strings.HasPrefix(input, "/switch") {
			if browserManager != nil {
				fmt.Println("🔄 Closing current browser...")
				browserManager.Close()
				browserManager = nil
				agentInstance = nil
			}
			fmt.Println("✅ Browser closed. Enter a new task to start a fresh browser session.")
			continue
		}

		// If browser not initialized yet, always use Chrome
		if browserManager == nil {
			fmt.Println("🌐 Launching Chrome browser...")

			var err error
			browserManager, err = browser.NewBrowserManagerWithType(ctx, "chrome")
			if err != nil {
				fmt.Printf("❌ Failed to initialize browser: %v\n\n", err)
				continue
			}

			agentInstance, err = agent.NewAgent(apiKey, browserManager)
			if err != nil {
				fmt.Printf("❌ Failed to initialize agent: %v\n\n", err)
				browserManager.Close()
				browserManager = nil
				continue
			}

			fmt.Println("✅ Browser ready! You can manually login to any services if needed.")
			fmt.Println()
		}

		fmt.Printf("🔄 Agent is working on: %s\n\n", input)
		err := agentInstance.ExecuteTask(ctx, input)
		if err != nil {
			fmt.Printf("❌ Error: %v\n\n", err)
		} else {
			fmt.Println("\n✅ Task completed!\n")
		}
	}
}
