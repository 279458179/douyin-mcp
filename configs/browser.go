package configs

// BrowserConfig holds browser configuration options
type BrowserConfig struct {
	Headless  bool
	BinPath   string
	Proxy     string
	Cookies   []byte
	UserAgent string
}

// DefaultBrowserConfig returns default browser configuration
func DefaultBrowserConfig() *BrowserConfig {
	return &BrowserConfig{
		Headless:  IsHeadless(),
		BinPath:   GetBrowserBin(),
		Proxy:     GetProxy(),
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	}
}

// BrowserOption is a function that modifies BrowserConfig
type BrowserOption func(*BrowserConfig)

// WithHeadless sets headless mode
func WithHeadless(h bool) BrowserOption {
	return func(c *BrowserConfig) {
		c.Headless = h
	}
}

// WithBinPath sets browser binary path
func WithBinPath(path string) BrowserOption {
	return func(c *BrowserConfig) {
		c.BinPath = path
	}
}

// WithProxy sets proxy
func WithProxy(proxy string) BrowserOption {
	return func(c *BrowserConfig) {
		c.Proxy = proxy
	}
}

// WithCookies sets cookies
func WithCookies(cookies []byte) BrowserOption {
	return func(c *BrowserConfig) {
		c.Cookies = cookies
	}
}

// WithUserAgent sets user agent
func WithUserAgent(ua string) BrowserOption {
	return func(c *BrowserConfig) {
		c.UserAgent = ua
	}
}

// ApplyOptions applies options to config
func (c *BrowserConfig) ApplyOptions(opts ...BrowserOption) *BrowserConfig {
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewBrowserConfig creates config with options
func NewBrowserConfig(opts ...BrowserOption) *BrowserConfig {
	return DefaultBrowserConfig().ApplyOptions(opts...)
}