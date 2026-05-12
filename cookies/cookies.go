package cookies

import (
	"encoding/json"
	"os"
	"path/filepath"

	"douyin-mcp/configs"

	"github.com/sirupsen/logrus"
)

// CookieEntry represents a single cookie
type CookieEntry struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Expires  int64  `json:"expires"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
}

// Cookier interface for cookie operations
type Cookier interface {
	Load() ([]byte, error)
	Save(data []byte) error
	Delete() error
	Exists() bool
}

// FileCookies implements Cookier with file storage
type FileCookies struct {
	path string
}

// NewFileCookies creates a new FileCookies
func NewFileCookies() *FileCookies {
	return &FileCookies{
		path: configs.GetCookiesPath(),
	}
}

// NewFileCookiesWithPath creates with custom path
func NewFileCookiesWithPath(path string) *FileCookies {
	return &FileCookies{
		path: path,
	}
}

// Load reads cookies from file
func (f *FileCookies) Load() ([]byte, error) {
	if !f.Exists() {
		return nil, nil
	}

	data, err := os.ReadFile(f.path)
	if err != nil {
		logrus.Errorf("Failed to read cookies from %s: %v", f.path, err)
		return nil, err
	}

	logrus.Infof("Loaded cookies from %s", f.path)
	return data, nil
}

// Save writes cookies to file
func (f *FileCookies) Save(data []byte) error {
	// Ensure directory exists
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		logrus.Errorf("Failed to create directory %s: %v", dir, err)
		return err
	}

	err := os.WriteFile(f.path, data, 0644)
	if err != nil {
		logrus.Errorf("Failed to save cookies to %s: %v", f.path, err)
		return err
	}

	logrus.Infof("Saved cookies to %s", f.path)
	return nil
}

// Delete removes cookie file
func (f *FileCookies) Delete() error {
	if !f.Exists() {
		return nil
	}

	err := os.Remove(f.path)
	if err != nil {
		logrus.Errorf("Failed to delete cookies file %s: %v", f.path, err)
		return err
	}

	logrus.Infof("Deleted cookies file %s", f.path)
	return nil
}

// Exists checks if cookie file exists
func (f *FileCookies) Exists() bool {
	_, err := os.Stat(f.path)
	return err == nil
}

// LoadAsJSON loads cookies as CookieEntry slice
func (f *FileCookies) LoadAsJSON() ([]CookieEntry, error) {
	data, err := f.Load()
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}

	var cookies []CookieEntry
	if err := json.Unmarshal(data, &cookies); err != nil {
		logrus.Errorf("Failed to parse cookies JSON: %v", err)
		return nil, err
	}

	return cookies, nil
}

// SaveAsJSON saves CookieEntry slice as JSON
func (f *FileCookies) SaveAsJSON(cookies []CookieEntry) error {
	data, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		logrus.Errorf("Failed to marshal cookies: %v", err)
		return err
	}
	return f.Save(data)
}