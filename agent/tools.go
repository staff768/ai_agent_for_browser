package agent

import (
	"encoding/json"
	"fmt"
)

type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

func GetToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "navigate_to",
			Description: "Navigate to a specific URL. Use this when you need to visit a website.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"url": map[string]interface{}{
						"type":        "string",
						"description": "The URL to navigate to (e.g., https://mail.yandex.ru)",
					},
				},
				"required": []string{"url"},
			},
		},
		{
			Name:        "get_page_info",
			Description: "Get information about the current page including URL, title, and visible text. Use this to understand what's on the page.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_interactive_elements",
			Description: "Get a list of all interactive elements (links, buttons, inputs) on the current page with their selectors and text. Use this to find elements you can interact with.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_visual_elements",
			Description: "Get a screenshot of the page with numbered markers on all interactive elements. Returns image and list of elements with IDs. Use this to SEE the page and understand visual context. Much more accurate than text-only.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "click_element_by_id",
			Description: "Click on an element using the ID from get_visual_elements. More reliable than CSS selectors.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"element_id": map[string]interface{}{
						"type":        "number",
						"description": "The numeric ID of the element from get_visual_elements (e.g., 5 for the element marked with '5')",
					},
				},
				"required": []string{"element_id"},
			},
		},
		{
			Name:        "click_element",
			Description: "Click on an element using a CSS selector. Use this to click buttons, links, or any clickable element.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"selector": map[string]interface{}{
						"type":        "string",
						"description": "CSS selector of the element to click (e.g., 'button.submit', '#login-btn')",
					},
				},
				"required": []string{"selector"},
			},
		},
		{
			Name:        "type_text",
			Description: "Type text into an input field using a CSS selector. Use this to fill forms or search boxes.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"selector": map[string]interface{}{
						"type":        "string",
						"description": "CSS selector of the input element",
					},
					"text": map[string]interface{}{
						"type":        "string",
						"description": "Text to type into the input",
					},
				},
				"required": []string{"selector", "text"},
			},
		},
		{
			Name:        "find_element_by_text",
			Description: "Find an element's selector by searching for specific text content. Use this when you know what text an element contains but don't know its selector.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"text": map[string]interface{}{
						"type":        "string",
						"description": "The text to search for in elements",
					},
				},
				"required": []string{"text"},
			},
		},
		{
			Name:        "evaluate_javascript",
			Description: "Execute JavaScript code in the page context. Use this for complex operations or to extract specific information.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"script": map[string]interface{}{
						"type":        "string",
						"description": "JavaScript code to execute",
					},
				},
				"required": []string{"script"},
			},
		},
		{
			Name:        "wait",
			Description: "Wait for a specified amount of time in milliseconds. Use this when you need to wait for page updates or animations.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"milliseconds": map[string]interface{}{
						"type":        "number",
						"description": "Number of milliseconds to wait",
					},
				},
				"required": []string{"milliseconds"},
			},
		},
		{
			Name:        "ask_user_confirmation",
			Description: "Ask the user for confirmation before performing a destructive action (like deleting emails, making payments, etc.). MUST be used before any destructive operation.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"action": map[string]interface{}{
						"type":        "string",
						"description": "Description of the action that needs confirmation",
					},
					"details": map[string]interface{}{
						"type":        "string",
						"description": "Additional details about what will happen",
					},
				},
				"required": []string{"action", "details"},
			},
		},
		{
			Name:        "select_multiple_elements",
			Description: "Select multiple elements at once (useful for checkboxes, batch operations). This is more efficient than clicking elements one by one.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"selector": map[string]interface{}{
						"type":        "string",
						"description": "CSS selector that matches multiple elements (e.g., 'input[type=checkbox]', '.email-item input')",
					},
					"count": map[string]interface{}{
						"type":        "number",
						"description": "How many elements to select (will select first N matching elements)",
					},
				},
				"required": []string{"selector", "count"},
			},
		},
		{
			Name:        "get_element_count",
			Description: "Count how many elements match a selector. Useful to verify results after actions (e.g., count emails before and after deletion).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"selector": map[string]interface{}{
						"type":        "string",
						"description": "CSS selector to count matching elements",
					},
				},
				"required": []string{"selector"},
			},
		},
		{
			Name:        "get_current_url",
			Description: "Get the current page URL. Use this to verify which page/section you're on (e.g., to confirm you're in spam folder, not inbox).",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "report_completion",
			Description: "Report task completion with a summary. Use this when the task is fully completed.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"summary": map[string]interface{}{
						"type":        "string",
						"description": "Summary of what was accomplished",
					},
				},
				"required": []string{"summary"},
			},
		},
	}
}

type ToolInput struct {
	URL          string  `json:"url,omitempty"`
	Selector     string  `json:"selector,omitempty"`
	Text         string  `json:"text,omitempty"`
	Script       string  `json:"script,omitempty"`
	Milliseconds float64 `json:"milliseconds,omitempty"`
	Action       string  `json:"action,omitempty"`
	Details      string  `json:"details,omitempty"`
	Summary      string  `json:"summary,omitempty"`
	Count        int     `json:"count,omitempty"`
	ElementID    int     `json:"element_id,omitempty"`
}

func ParseToolInput(inputJSON string) (*ToolInput, error) {
	var input ToolInput
	err := json.Unmarshal([]byte(inputJSON), &input)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tool input: %w", err)
	}
	return &input, nil
}
