package main

import (
	"flag"
	"os"

	"douyin-mcp/configs"

	"github.com/sirupsen/logrus"
)

func main() {
	// Parse CLI flags
	headless := flag.Bool("headless", true, "Run browser in headless mode")
	binPath := flag.String("bin", "", "Browser binary path")
	port := flag.Int("port", 18070, "Server port")
	proxy := flag.String("proxy", "", "HTTP proxy URL")
	cookiesPath := flag.String("cookies", "", "Cookies storage path")
	debug := flag.Bool("debug", false, "Enable debug logging")
	flag.Parse()

	// Setup logging
	if *debug {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Apply configuration
	configs.InitHeadless(*headless)
	if *binPath != "" {
		configs.SetBrowserBin(*binPath)
	}
	if *port != 18070 {
		configs.SetPort(*port)
	}
	if *proxy != "" {
		configs.SetProxy(*proxy)
	}
	if *cookiesPath != "" {
		configs.SetCookiesPath(*cookiesPath)
	}

	// Apply environment variables if set
	if envBin := os.Getenv("ROD_BROWSER_BIN"); envBin != "" && *binPath == "" {
		configs.SetBrowserBin(envBin)
	}
	if envCookies := os.Getenv("COOKIES_PATH"); envCookies != "" && *cookiesPath == "" {
		configs.SetCookiesPath(envCookies)
	}
	if envProxy := os.Getenv("DY_PROXY"); envProxy != "" && *proxy == "" {
		configs.SetProxy(envProxy)
	}
	if envPort := os.Getenv("DY_PORT"); envPort != "" && *port == 18070 {
		// Parse env port
		var parsed int
		for _, c := range envPort {
			if c >= '0' && c <= '9' {
				parsed = parsed * 10 + int(c - '0')
			}
		}
		if parsed > 0 {
			configs.SetPort(parsed)
		}
	}
	if envHeadless := os.Getenv("DY_HEADLESS"); envHeadless != "" {
		if envHeadless == "false" || envHeadless == "0" {
			configs.InitHeadless(false)
		}
	}

	logrus.Info("=== Douyin MCP Server ===")
	logrus.Infof("Configuration:")
	logrus.Infof("  Headless: %v", configs.IsHeadless())
	logrus.Infof("  Browser Bin: %s", configs.GetBrowserBin())
	logrus.Infof("  Port: %d", configs.GetPort())
	logrus.Infof("  Proxy: %s", configs.GetProxy())
	logrus.Infof("  Cookies Path: %s", configs.GetCookiesPath())

	// Create service
	service, err := NewDouyinService()
	if err != nil {
		logrus.Fatalf("Failed to create service: %v", err)
	}

	// Create and start app server
	appServer := NewAppServer(service)

	if err := appServer.Start(); err != nil {
		logrus.Fatalf("Server error: %v", err)
	}
}