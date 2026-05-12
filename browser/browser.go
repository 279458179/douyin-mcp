package browser

import (
	"fmt"
	"math/rand"
	"time"

	"douyin-mcp/configs"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
)

// DouyinBrowser wraps rod browser for Douyin operations
type DouyinBrowser struct {
	browser *rod.Browser
	config  *configs.BrowserConfig
}

// WithHeadless returns a configs.BrowserOption for headless mode
func WithHeadless(h bool) configs.BrowserOption {
	return configs.WithHeadless(h)
}

// WithBinPath returns a configs.BrowserOption for browser binary path
func WithBinPath(path string) configs.BrowserOption {
	return configs.WithBinPath(path)
}

// WithProxy returns a configs.BrowserOption for proxy
func WithProxy(proxy string) configs.BrowserOption {
	return configs.WithProxy(proxy)
}

// WithCookies returns a configs.BrowserOption for cookies
func WithCookies(cookies []byte) configs.BrowserOption {
	return configs.WithCookies(cookies)
}

// New creates a new DouyinBrowser
func New(opts ...configs.BrowserOption) (*DouyinBrowser, error) {
	config := configs.NewBrowserConfig(opts...)

	logrus.Infof("Creating browser: headless=%v, bin=%s", config.Headless, config.BinPath)

	// Use environment variable or auto-detect
	browserPath := config.BinPath
	if browserPath == "" {
		// Auto-detect Chrome on Windows
		browserPath = "C:/Program Files/Google/Chrome/Application/chrome.exe"
	}

	// Create launcher with explicit browser path
	l := launcher.New().
		Bin(browserPath).
		Headless(config.Headless).
		NoSandbox(true).
		Set("disable-gpu").
		Set("disable-dev-shm-usage")

	// Launch browser
	url, err := l.Launch()
	if err != nil {
		logrus.Errorf("Failed to launch browser: %v", err)
		return nil, fmt.Errorf("failed to launch browser: %w", err)
	}

	logrus.Infof("Browser launched with URL: %s", url)

	browser := rod.New().ControlURL(url).MustConnect()

	return &DouyinBrowser{
		browser: browser,
		config:  config,
	}, nil
}

// NewPage creates a new page
func (b *DouyinBrowser) NewPage(url string) (*rod.Page, error) {
	page := b.browser.MustPage(url)

	// Wait for page load
	page.MustWaitLoad()

	logrus.Infof("Created new page: %s", url)
	return page, nil
}

// Close closes the browser
func (b *DouyinBrowser) Close() error {
	return b.browser.Close()
}

// GetBrowser returns underlying rod browser
func (b *DouyinBrowser) GetBrowser() *rod.Browser {
	return b.browser
}

// HumanizedClick performs human-like click with jitter
func HumanizedClick(page *rod.Page, selector string) error {
	elem := page.MustElement(selector)
	shape := elem.MustShape()
	box := shape.Box()

	// Get center coordinates
	centerX := box.X + box.Width/2
	centerY := box.Y + box.Height/2

	// Add jitter
	jitterX, jitterY := addJitter(centerX, centerY)

	// Simulate human-like mouse movement
	page.Mouse.MustMoveTo(jitterX, jitterY)
	time.Sleep(randomDelay(50, 150))

	// Click
	page.Mouse.MustDown(proto.InputMouseButtonLeft)
	time.Sleep(randomDelay(30, 80))
	page.Mouse.MustUp(proto.InputMouseButtonLeft)

	logrus.Debugf("Humanized click on %s at (%.2f, %.2f)", selector, jitterX, jitterY)
	return nil
}

// HumanizedScroll performs human-like scroll
func HumanizedScroll(page *rod.Page, distance int) error {
	steps := distance / 100
	for i := 0; i < steps; i++ {
		page.Mouse.Scroll(0, 100, 1)
		time.Sleep(randomDelay(100, 300))
	}
	return nil
}

// WaitForElement waits for element with timeout
func WaitForElement(page *rod.Page, selector string, timeout time.Duration) (*rod.Element, error) {
	return page.Timeout(timeout).Element(selector)
}

// ExecuteJS executes JavaScript
func ExecuteJS(page *rod.Page, script string) (interface{}, error) {
	result, _ := page.Eval(script)
	return result.Value, nil
}

// Helper functions
func addJitter(x, y float64) (float64, float64) {
	jitterX := rand.Float64() * 5 - 2.5
	jitterY := rand.Float64() * 5 - 2.5
	return x + jitterX, y + jitterY
}

func randomDelay(minMs, maxMs int) time.Duration {
	if minMs >= maxMs {
		return time.Duration(minMs) * time.Millisecond
	}
	delta := rand.Intn(maxMs - minMs)
	return time.Duration(minMs + delta) * time.Millisecond
}