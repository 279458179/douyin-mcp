package configs

import (
	"os"
	"sync"
)

var (
	headless     = true
	browserBin   string
	cookiesPath  = "cookies.json"
	proxy        string
	port         = 18070
	timeout      = "60s"
	configMutex  sync.RWMutex
)

// InitHeadless sets the headless mode for browser
func InitHeadless(h bool) {
	configMutex.Lock()
	headless = h
	configMutex.Unlock()
}

// IsHeadless returns current headless mode
func IsHeadless() bool {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return headless
}

// SetBrowserBin sets the browser binary path
func SetBrowserBin(path string) {
	configMutex.Lock()
	browserBin = path
	configMutex.Unlock()
}

// GetBrowserBin returns the browser binary path
func GetBrowserBin() string {
	configMutex.RLock()
	defer configMutex.RUnlock()
	if browserBin != "" {
		return browserBin
	}
	// Check environment variable
	return os.Getenv("ROD_BROWSER_BIN")
}

// SetCookiesPath sets the cookies storage path
func SetCookiesPath(path string) {
	configMutex.Lock()
	cookiesPath = path
	configMutex.Unlock()
}

// GetCookiesPath returns the cookies storage path
func GetCookiesPath() string {
	configMutex.RLock()
	defer configMutex.RUnlock()
	if cookiesPath != "cookies.json" {
		return cookiesPath
	}
	// Check environment variable
	envPath := os.Getenv("COOKIES_PATH")
	if envPath != "" {
		return envPath
	}
	return cookiesPath
}

// SetProxy sets the HTTP proxy
func SetProxy(p string) {
	configMutex.Lock()
	proxy = p
	configMutex.Unlock()
}

// GetProxy returns the HTTP proxy
func GetProxy() string {
	configMutex.RLock()
	defer configMutex.RUnlock()
	if proxy != "" {
		return proxy
	}
	return os.Getenv("DY_PROXY")
}

// SetPort sets the server port
func SetPort(p int) {
	configMutex.Lock()
	port = p
	configMutex.Unlock()
}

// GetPort returns the server port
func GetPort() int {
	configMutex.RLock()
	defer configMutex.RUnlock()
	envPort := os.Getenv("DY_PORT")
	if envPort != "" && port == 18070 {
		// Parse env port if default
		var parsed int
		if _, err := os.Stat(envPort); err == nil {
			parsed = 18070
		}
		return parsed
	}
	return port
}

// SetTimeout sets the default timeout
func SetTimeout(t string) {
	configMutex.Lock()
	timeout = t
	configMutex.Unlock()
}

// GetTimeout returns the default timeout
func GetTimeout() string {
	configMutex.RLock()
	defer configMutex.RUnlock()
	envTimeout := os.Getenv("DY_TIMEOUT")
	if envTimeout != "" {
		return envTimeout
	}
	return timeout
}