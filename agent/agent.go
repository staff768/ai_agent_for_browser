package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"AI_Agent_Test_Task/browser"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type Agent struct {
	apiKey          string
	client          *anthropic.Client
	browser         *browser.BrowserManager
	context         []anthropic.MessageParam
	visualElements  []map[string]interface{}
	currentTaskGoal string
}

func NewAgent(apiKey string, browserManager *browser.BrowserManager) (*Agent, error) {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))

	return &Agent{
		apiKey:          apiKey,
		client:          client,
		browser:         browserManager,
		context:         []anthropic.MessageParam{},
		visualElements:  []map[string]interface{}{},
		currentTaskGoal: "",
	}, nil
}

func (a *Agent) ExecuteTask(ctx context.Context, task string) error {
	a.context = []anthropic.MessageParam{}
	a.currentTaskGoal = task

	a.addUserMessage(fmt.Sprintf(`You are an autonomous AI agent that controls a web browser to complete tasks.

Task: %s

CRITICAL RULES (must follow):
1. You must figure out what to do on your own - no one will tell you the steps
2. You must find selectors dynamically by exploring the page
3. ALWAYS verify WHERE you are - check current URL to ensure you're in the correct page section
4. ALWAYS verify results after important actions - don't just assume they worked
5. If something doesn't work, try different approaches
6. For destructive actions (delete, purchase, etc.), ALWAYS use ask_user_confirmation tool first

VISION TOOLS (highly recommended):
- Use get_visual_elements to SEE the page with numbered markers on elements
- This is much more accurate than text-only tools
- You can then click_element_by_id using the marker numbers you see

EFFICIENCY TIPS:
- Use select_multiple_elements for batch operations (much faster than one-by-one)
- Use get_element_count to verify results (count before and after actions)
- Use wait tool after critical actions to let pages update
- Don't open/read items individually if you can work with them in bulk

VERIFICATION IS MANDATORY:
After any critical action (delete, add to cart, submit form):
1. Wait for page to update (use wait tool, 2-3 seconds)
2. Re-check the page (use get_page_info or get_element_count)
3. Confirm the action actually happened
4. If not - try again with different approach

STRUCTURED THINKING (Chain of Thought):
Before each action, you MUST structure your thinking:
1. GOAL: Restate what you're trying to achieve (the original task)
2. OBSERVATION: What do you currently see on the page?
3. THOUGHT: What does this mean for your goal? Are you on the right track?
4. PLAN: What specific actions will you take next (2-3 steps)?
5. RISK: What could go wrong? How will you verify success?
6. ACTION: Execute the tool calls

Example format in your response:
GOAL: [Restate the task]
OBSERVATION: [What I see]
THOUGHT: [My analysis]
PLAN: [My next steps]
RISK: [What could fail]
ACTION: [Tool calls]

Start by analyzing what needs to be done and planning an efficient approach.`, task))

	maxIterations := 50
	for i := 0; i < maxIterations; i++ {
		fmt.Printf("🤔 Thinking (iteration %d/%d)...\n", i+1, maxIterations)

		response, err := a.callClaude(ctx)
		if err != nil {
			return fmt.Errorf("Claude API error: %w", err)
		}

		if response.StopReason == "end_turn" {
			fmt.Println("✅ Agent finished thinking")
			return nil
		}

		toolResults := []anthropic.ContentBlockParamUnion{}
		completed := false

		for _, block := range response.Content {
			switch content := block.AsUnion().(type) {
			case anthropic.TextBlock:
				fmt.Printf("💭 Agent: %s\n", content.Text)

			case anthropic.ToolUseBlock:
				fmt.Printf("🔧 Using tool: %s\n", content.Name)

				result, err := a.executeTool(content.Name, content.Input)
				if err != nil {
					fmt.Printf("❌ Tool error: %v\n", err)
					result = fmt.Sprintf("Error: %v", err)
				} else {
					fmt.Printf("✓ Tool result: %s\n", truncateString(result, 200))
				}

				if content.Name == "report_completion" {
					completed = true
				}

				toolResults = append(toolResults, anthropic.NewToolResultBlock(content.ID, result, false))
			}
		}

		if completed {
			return nil
		}

		if len(toolResults) > 0 {
			a.addToolResults(toolResults)
		}
	}

	return fmt.Errorf("max iterations reached without completion")
}

func (a *Agent) callClaude(ctx context.Context) (*anthropic.Message, error) {
	tools := GetToolDefinitions()
	toolParams := []anthropic.ToolParam{}

	for _, tool := range tools {
		schemaJSON, _ := json.Marshal(tool.InputSchema)
		var schema interface{}
		json.Unmarshal(schemaJSON, &schema)

		toolParams = append(toolParams, anthropic.ToolParam{
			Name:        anthropic.F(tool.Name),
			Description: anthropic.F(tool.Description),
			InputSchema: anthropic.F(schema),
		})
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.F("claude-sonnet-4-20250514"),
		MaxTokens: anthropic.Int(4096),
		Messages:  anthropic.F(a.context),
		Tools:     anthropic.F(toolParams),
	}

	message, err := a.client.Messages.New(ctx, params)
	if err != nil {
		return nil, err
	}

	a.addAssistantMessage(message.Content)

	return message, nil
}

func (a *Agent) executeTool(name string, input interface{}) (string, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("failed to marshal input: %w", err)
	}

	toolInput, err := ParseToolInput(string(inputJSON))
	if err != nil {
		return "", err
	}

	switch name {
	case "navigate_to":
		err := a.browser.NavigateTo(toolInput.URL)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Navigated to %s", toolInput.URL), nil

	case "get_page_info":
		info, err := a.browser.GetPageInfo()
		if err != nil {
			return "", err
		}
		result, _ := json.MarshalIndent(info, "", "  ")
		return string(result), nil

	case "get_interactive_elements":
		elements, err := a.browser.GetInteractiveElements()
		if err != nil {
			return "", err
		}
		result, _ := json.MarshalIndent(elements, "", "  ")
		return string(result), nil

	case "get_visual_elements":
		_, elements, err := a.browser.GetInteractiveElementsWithScreenshot()
		if err != nil {
			return "", err
		}
		a.visualElements = elements

		result, _ := json.MarshalIndent(elements, "", "  ")
		return fmt.Sprintf("Visual markers added to page with %d numbered elements visible in browser. Elements list:\n%s\n\nYou can now click elements by their ID number using click_element_by_id.", len(elements), string(result)), nil

	case "click_element_by_id":
		var selector string
		for _, el := range a.visualElements {
			if id, ok := el["id"].(float64); ok && int(id) == toolInput.ElementID {
				if sel, ok := el["selector"].(string); ok {
					selector = sel
					break
				}
			}
		}

		if selector == "" {
			return "", fmt.Errorf("element with ID %d not found - did you call get_visual_elements first?", toolInput.ElementID)
		}

		err := a.browser.Click(selector)
		if err != nil {
			return "", err
		}
		time.Sleep(2000 * time.Millisecond)
		return fmt.Sprintf("Clicked element ID %d (selector: %s)", toolInput.ElementID, selector), nil

	case "click_element":
		err := a.browser.Click(toolInput.Selector)
		if err != nil {
			return "", err
		}
		time.Sleep(2000 * time.Millisecond)
		return fmt.Sprintf("Clicked element: %s", toolInput.Selector), nil

	case "type_text":
		err := a.browser.Type(toolInput.Selector, toolInput.Text)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Typed text into %s", toolInput.Selector), nil

	case "find_element_by_text":
		selector, err := a.browser.GetElementByText(toolInput.Text)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Found element with selector: %s", selector), nil

	case "evaluate_javascript":
		result, err := a.browser.Evaluate(toolInput.Script)
		if err != nil {
			return "", err
		}
		resultStr, _ := json.Marshal(result)
		return string(resultStr), nil

	case "wait":
		duration := time.Duration(toolInput.Milliseconds) * time.Millisecond
		time.Sleep(duration)
		return fmt.Sprintf("Waited for %d milliseconds", int(toolInput.Milliseconds)), nil

	case "select_multiple_elements":
		selected, err := a.browser.SelectMultipleElements(toolInput.Selector, toolInput.Count)
		if err != nil {
			return "", err
		}
		time.Sleep(1000 * time.Millisecond)
		return fmt.Sprintf("Selected %d elements using selector: %s", selected, toolInput.Selector), nil

	case "get_element_count":
		count, err := a.browser.GetElementCount(toolInput.Selector)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Found %d elements matching selector: %s", count, toolInput.Selector), nil

	case "ask_user_confirmation":
		return a.askUserConfirmation(toolInput.Action, toolInput.Details)

	case "get_current_url":
		url := a.browser.GetCurrentURL()
		return fmt.Sprintf("Current URL: %s", url), nil

	case "report_completion":
		fmt.Printf("\n📋 Task Summary: %s\n", toolInput.Summary)
		return "Task completed successfully", nil

	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

func (a *Agent) askUserConfirmation(action, details string) (string, error) {
	fmt.Printf("\n⚠️  CONFIRMATION REQUIRED\n")
	fmt.Printf("Action: %s\n", action)
	fmt.Printf("Details: %s\n", details)
	fmt.Print("Do you want to proceed? (yes/no): ")

	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	response = strings.TrimSpace(strings.ToLower(response))
	if response == "yes" || response == "y" {
		return "User confirmed: proceed with the action", nil
	}

	return "User declined: do not proceed with this action", nil
}

func (a *Agent) addUserMessage(content string) {
	a.context = append(a.context, anthropic.NewUserMessage(anthropic.NewTextBlock(content)))
}

func (a *Agent) addAssistantMessage(content []anthropic.ContentBlock) {
	blocks := make([]anthropic.ContentBlockParamUnion, len(content))
	for i, block := range content {
		switch b := block.AsUnion().(type) {
		case anthropic.TextBlock:
			blocks[i] = anthropic.NewTextBlock(b.Text)
		case anthropic.ToolUseBlock:
			blocks[i] = anthropic.ToolUseBlockParam{
				ID:    anthropic.F(b.ID),
				Name:  anthropic.F(b.Name),
				Input: anthropic.F[interface{}](b.Input),
				Type:  anthropic.F(anthropic.ToolUseBlockParamTypeToolUse),
			}
		}
	}
	a.context = append(a.context, anthropic.NewAssistantMessage(blocks...))
}

func (a *Agent) addToolResults(results []anthropic.ContentBlockParamUnion) {
	a.context = append(a.context, anthropic.NewUserMessage(results...))
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
