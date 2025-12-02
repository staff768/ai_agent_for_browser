package browser

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/playwright-community/playwright-go"
)

type BrowserManager struct {
	pw      *playwright.Playwright
	browser playwright.Browser
	context playwright.BrowserContext
	page    playwright.Page
}

func DetectBrowserFromPrompt(prompt string) string {
	promptLower := strings.ToLower(prompt)

	if strings.Contains(promptLower, "firefox") ||
		strings.Contains(promptLower, "фаерфокс") ||
		strings.Contains(promptLower, "файрфокс") {
		return "firefox"
	}

	if strings.Contains(promptLower, "яндекс браузер") ||
		strings.Contains(promptLower, "yandex browser") {
		return "chrome"
	}

	return "chrome"
}

func NewBrowserManager(ctx context.Context) (*BrowserManager, error) {
	return NewBrowserManagerWithType(ctx, "")
}

func NewBrowserManagerWithType(ctx context.Context, browserType string) (*BrowserManager, error) {
	err := playwright.Install()
	if err != nil {
		return nil, fmt.Errorf("failed to install playwright: %w", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to start playwright: %w", err)
	}

	if browserType == "" {
		browserType = os.Getenv("BROWSER_TYPE")
	}
	if browserType == "" {
		browserType = "firefox"
	}

	var context playwright.BrowserContext
	var browserInstance playwright.Browser

	switch strings.ToLower(browserType) {
	case "firefox":
		fmt.Println("🦊 Launching Firefox with persistent profile...")
		userDataDir := "./browser-data-firefox"
		os.MkdirAll(userDataDir, 0755)
		context, err = pw.Firefox.LaunchPersistentContext(userDataDir, playwright.BrowserTypeLaunchPersistentContextOptions{
			Headless: playwright.Bool(false),
			Viewport: &playwright.Size{Width: 1920, Height: 1080},
			Args: []string{
				"--start-maximized",
			},
		})
		if err != nil {
			pw.Stop()
			return nil, fmt.Errorf("failed to launch Firefox: %w", err)
		}

	case "chromium", "chrome":
		fmt.Println("🌐 Launching Chrome with your default profile...")

		chromePaths := []string{
			"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
			"C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe",
			os.Getenv("LOCALAPPDATA") + "\\Google\\Chrome\\Application\\chrome.exe",
		}

		var executablePath string
		for _, path := range chromePaths {
			if _, err := os.Stat(path); err == nil {
				executablePath = path
				fmt.Printf("✓ Found Chrome at: %s\n", path)
				break
			}
		}

		if executablePath == "" {
			fmt.Println("⚠️  Chrome not found, using Playwright's Chromium")
		}

		tempDir := os.TempDir()
		userDataDir := tempDir + "\\chrome-agent-profile"

		fmt.Printf("📁 Using agent profile at: %s\n", userDataDir)
		fmt.Println("   (After first login, credentials will be saved)")

		if err := os.MkdirAll(userDataDir, 0755); err != nil {
			fmt.Printf("⚠️  Warning: Could not create profile directory: %v\n", err)
		}

		options := playwright.BrowserTypeLaunchPersistentContextOptions{
			Headless: playwright.Bool(false),
			Viewport: &playwright.Size{Width: 1920, Height: 1080},
			Args: []string{
				"--start-maximized",
				"--disable-blink-features=AutomationControlled",
				"--disable-dev-shm-usage",
				"--no-sandbox",
			},
		}

		if executablePath != "" {
			options.ExecutablePath = playwright.String(executablePath)
		}

		context, err = pw.Chromium.LaunchPersistentContext(userDataDir, options)
		if err != nil {
			pw.Stop()
			return nil, fmt.Errorf("failed to launch Chrome: %w", err)
		}

		fmt.Println("✓ Chrome launched successfully!")

	default:
		pw.Stop()
		return nil, fmt.Errorf("unsupported browser type: %s (use 'firefox' or 'chromium')", browserType)
	}

	pages := context.Pages()
	var page playwright.Page

	if len(pages) > 0 {
		page = pages[0]
	} else {
		page, err = context.NewPage()
		if err != nil {
			context.Close()
			if browserInstance != nil {
				browserInstance.Close()
			}
			pw.Stop()
			return nil, fmt.Errorf("failed to create page: %w", err)
		}
	}

	return &BrowserManager{
		pw:      pw,
		browser: browserInstance,
		context: context,
		page:    page,
	}, nil
}

func (bm *BrowserManager) Close() error {
	if bm.context != nil {
		bm.context.Close()
	}
	if bm.browser != nil {
		bm.browser.Close()
	}
	if bm.pw != nil {
		return bm.pw.Stop()
	}
	return nil
}

func (bm *BrowserManager) GetPageInfo() (map[string]interface{}, error) {
	url := bm.page.URL()
	title, _ := bm.page.Title()

	bodyText, err := bm.page.Evaluate("() => document.body.innerText")
	if err != nil {
		bodyText = ""
	}

	text := fmt.Sprintf("%v", bodyText)
	if len(text) > 3000 {
		text = text[:3000] + "... (truncated)"
	}

	return map[string]interface{}{
		"url":   url,
		"title": title,
		"text":  text,
	}, nil
}

func (bm *BrowserManager) GetInteractiveElementsWithScreenshot() ([]byte, []map[string]interface{}, error) {
	elements, err := bm.page.Evaluate(`() => {
		// Remove any existing markers
		document.querySelectorAll('.ai-agent-marker').forEach(el => el.remove());

		const elements = [];
		const selectors = [
			'a[href]',
			'button',
			'input',
			'select',
			'textarea',
			'[onclick]',
			'[role="button"]'
		];

		let markerId = 1;

		selectors.forEach(selector => {
			const found = document.querySelectorAll(selector);
			found.forEach((el) => {
				if (!el.offsetParent && el.tagName !== 'INPUT') return;

				const rect = el.getBoundingClientRect();
				if (rect.width === 0 || rect.height === 0) return;
				if (rect.top > window.innerHeight || rect.bottom < 0) return; // Skip off-screen

				let text = el.innerText || el.textContent || el.value || el.placeholder || '';
				text = text.trim().substring(0, 100);

				// Create visual marker
				const marker = document.createElement('div');
				marker.className = 'ai-agent-marker';
				marker.textContent = markerId;
				marker.style.cssText = 'position: absolute; background: red; color: white; font-weight: bold; ' +
					'padding: 2px 6px; border-radius: 3px; font-size: 12px; z-index: 999999; ' +
					'pointer-events: none; border: 2px solid yellow;';
				marker.style.left = (rect.left + window.scrollX) + 'px';
				marker.style.top = (rect.top + window.scrollY) + 'px';
				document.body.appendChild(marker);

				// Store element data with marker ID
				const id = el.id ? '#' + el.id : '';
				const classes = el.className ? '.' + el.className.split(' ').filter(c => c && c !== 'ai-agent-marker').join('.') : '';
				const tag = el.tagName.toLowerCase();

				// Generate unique selector
				let selectorStr = tag + id + classes;
				if (!id && !classes) {
					selectorStr = tag + ':nth-of-type(' + Array.from(el.parentNode.children).indexOf(el) + ')';
				}

				elements.push({
					id: markerId,
					tag: tag,
					selector: selectorStr,
					text: text,
					type: el.type || '',
					href: el.href || '',
					name: el.name || '',
					ariaLabel: el.getAttribute('aria-label') || ''
				});

				markerId++;

				// Limit to 30 elements to avoid clutter
				if (markerId > 30) return;
			});
		});

		return elements;
	}`)

	if err != nil {
		return nil, nil, err
	}

	screenshot, err := bm.page.Screenshot()
	if err != nil {
		bm.page.Evaluate(`() => document.querySelectorAll('.ai-agent-marker').forEach(el => el.remove())`)
		return nil, nil, err
	}

	bm.page.Evaluate(`() => document.querySelectorAll('.ai-agent-marker').forEach(el => el.remove())`)

	result := []map[string]interface{}{}
	if arr, ok := elements.([]interface{}); ok {
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				result = append(result, m)
			}
		}
	}

	return screenshot, result, nil
}

func (bm *BrowserManager) GetInteractiveElements() ([]map[string]interface{}, error) {
	elements, err := bm.page.Evaluate(`() => {
		const elements = [];
		const selectors = [
			'a[href]',
			'button',
			'input',
			'select',
			'textarea',
			'[onclick]',
			'[role="button"]'
		];

		selectors.forEach(selector => {
			const found = document.querySelectorAll(selector);
			found.forEach((el, idx) => {
				if (!el.offsetParent && el.tagName !== 'INPUT') return; // Skip hidden elements

				const rect = el.getBoundingClientRect();
				if (rect.width === 0 || rect.height === 0) return; // Skip invisible

				let text = el.innerText || el.textContent || el.value || el.placeholder || '';
				text = text.trim().substring(0, 100);

				const id = el.id ? '#' + el.id : '';
				const classes = el.className ? '.' + el.className.split(' ').filter(c => c).join('.') : '';
				const tag = el.tagName.toLowerCase();

				let selectorStr = tag + id + classes;
				if (!id && !classes) {
					selectorStr = selector + ':nth-of-type(' + (idx + 1) + ')';
				}

				elements.push({
					tag: tag,
					selector: selectorStr,
					text: text,
					type: el.type || '',
					href: el.href || '',
					name: el.name || '',
					ariaLabel: el.getAttribute('aria-label') || ''
				});
			});
		});

		return elements.slice(0, 50); // Limit to avoid token overflow
	}`)

	if err != nil {
		return nil, err
	}

	result := []map[string]interface{}{}
	if arr, ok := elements.([]interface{}); ok {
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				result = append(result, m)
			}
		}
	}

	return result, nil
}

func (bm *BrowserManager) NavigateTo(url string) error {
	_, err := bm.page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateLoad,
		Timeout:   playwright.Float(30000),
	})
	if err != nil {
		return err
	}
	bm.page.WaitForTimeout(2000)
	return nil
}

func (bm *BrowserManager) Click(selector string) error {
	return bm.page.Click(selector, playwright.PageClickOptions{
		Timeout: playwright.Float(5000),
	})
}

func (bm *BrowserManager) Type(selector, text string) error {
	return bm.page.Fill(selector, text)
}

func (bm *BrowserManager) WaitForNavigation() error {
	err := bm.page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State: playwright.LoadStateNetworkidle,
	})
	return err
}

func (bm *BrowserManager) GetCurrentURL() string {
	return bm.page.URL()
}

func (bm *BrowserManager) Screenshot() ([]byte, error) {
	return bm.page.Screenshot()
}

func (bm *BrowserManager) Evaluate(script string) (interface{}, error) {
	return bm.page.Evaluate(script)
}

func (bm *BrowserManager) SelectMultipleElements(selector string, count int) (int, error) {
	selected, err := bm.page.Evaluate(fmt.Sprintf(`(selector, count) => {
		const elements = Array.from(document.querySelectorAll(selector));
		let selected = 0;

		for (let i = 0; i < Math.min(count, elements.length); i++) {
			const el = elements[i];

			// Check if it's a checkbox
			if (el.type === 'checkbox' && !el.checked) {
				el.click();
				selected++;
			}
			// Or any other clickable element
			else if (el.tagName === 'BUTTON' || el.tagName === 'A' || el.onclick) {
				el.click();
				selected++;
			}
		}

		return selected;
	}`, selector, count))

	if err != nil {
		return 0, err
	}

	if num, ok := selected.(float64); ok {
		return int(num), nil
	}

	return 0, fmt.Errorf("unexpected return type from select multiple")
}

func (bm *BrowserManager) GetElementCount(selector string) (int, error) {
	count, err := bm.page.Evaluate(fmt.Sprintf(`(selector) => {
		return document.querySelectorAll(selector).length;
	}`, selector))

	if err != nil {
		return 0, err
	}

	if num, ok := count.(float64); ok {
		return int(num), nil
	}

	return 0, fmt.Errorf("unexpected return type from count")
}

func (bm *BrowserManager) GetElementByText(text string) (string, error) {
	selector, err := bm.page.Evaluate(fmt.Sprintf(`() => {
		const xpath = "//*[contains(text(), '%s')]";
		const result = document.evaluate(xpath, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null);
		if (result.singleNodeValue) {
			const el = result.singleNodeValue;
			const id = el.id ? '#' + el.id : '';
			const classes = el.className ? '.' + el.className.split(' ').filter(c => c).join('.') : '';
			const tag = el.tagName.toLowerCase();
			return tag + id + classes;
		}
		return null;
	}`, strings.ReplaceAll(text, "'", "\\'")))

	if err != nil {
		return "", err
	}

	if selector == nil {
		return "", fmt.Errorf("element not found with text: %s", text)
	}

	return fmt.Sprintf("%v", selector), nil
}
