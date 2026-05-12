package douyin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"douyin-mcp/browser"
	"douyin-mcp/configs"
	"douyin-mcp/cookies"

	"github.com/avast/retry-go/v4"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
)

// LoginPhase represents the current login state
type LoginPhase string

const (
	PhaseQRCode    LoginPhase = "qrcode"
	PhaseSMSVerify LoginPhase = "sms_verification"
	PhaseSMSInput  LoginPhase = "sms_code_input"
	PhaseLoggedIn  LoginPhase = "logged_in"
)

// LoginResult holds login status information
type LoginResult struct {
	Phase     LoginPhase `json:"phase"`
	QRImage   string     `json:"qr_image"`
	NeedSMS   bool       `json:"need_sms"`
	Message   string     `json:"message"`
	Success   bool       `json:"success"`
}

// LoginService handles Douyin login operations
type LoginService struct {
	browser     *browser.DouyinBrowser
	cookies     cookies.Cookier
	currentPage *rod.Page
}

// NewLoginService creates a new login service
func NewLoginService() (*LoginService, error) {
	cookieManager := cookies.NewFileCookies()

	br, err := browser.New(
		browser.WithHeadless(configs.IsHeadless()),
		browser.WithBinPath(configs.GetBrowserBin()),
		browser.WithProxy(configs.GetProxy()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create browser: %w", err)
	}

	return &LoginService{
		browser: br,
		cookies: cookieManager,
	}, nil
}

// NewLoginServiceWithBrowser creates login service with existing browser
func NewLoginServiceWithBrowser(br *browser.DouyinBrowser, ck cookies.Cookier) *LoginService {
	return &LoginService{
		browser: br,
		cookies: ck,
	}
}

// Close closes the login service
func (s *LoginService) Close() error {
	if s.currentPage != nil {
		s.currentPage.Close()
	}
	if s.browser != nil {
		return s.browser.Close()
	}
	return nil
}

// CheckLoginStatus verifies current authentication state
func (s *LoginService) CheckLoginStatus(ctx context.Context) (*LoginResult, error) {
	logrus.Info("Checking Douyin login status")

	page, err := s.browser.NewPage("https://creator.douyin.com")
	if err != nil {
		return nil, fmt.Errorf("failed to navigate to creator portal: %w", err)
	}
	s.currentPage = page

	// Wait for page to stabilize
	time.Sleep(2 * time.Second)

	// Check for logged-in indicator
	isLoggedIn := s.detectLoginState(page)

	if isLoggedIn {
		// Save cookies
		cookieData := page.MustCookies()
		if len(cookieData) > 0 {
			data := cookiesToJSON(cookieData)
			s.cookies.Save(data)
		}

		return &LoginResult{
			Phase:   PhaseLoggedIn,
			Success: true,
			Message: "已登录抖音创作者中心",
		}, nil
	}

	// Check if on login page with QR code
	hasQRCode, _, _ := page.Has(".qrcode-img")
	if hasQRCode {
		return &LoginResult{
			Phase:   PhaseQRCode,
			Message: "需要扫码登录",
		}, nil
	}

	return &LoginResult{
		Phase:   PhaseQRCode,
		Message: "未登录，请获取二维码",
	}, nil
}

// detectLoginState checks if user is logged in
func (s *LoginService) detectLoginState(page *rod.Page) bool {
	// Try multiple selectors for logged-in state
	loginIndicators := []string{
		".user-avatar",
		".user-name",
		"[class*='user-info']",
		".header-user",
	}

	for _, selector := range loginIndicators {
		has, _, _ := page.Has(selector)
		if has {
			logrus.Debugf("Found login indicator: %s", selector)
			return true
		}
	}

	return false
}

// GetLoginQRCode extracts QR code image for scanning
func (s *LoginService) GetLoginQRCode(ctx context.Context) (*LoginResult, error) {
	logrus.Info("Getting Douyin login QR code")

	// Navigate to login page
	page, err := s.browser.NewPage("https://www.douyin.com/passport/web/login")
	if err != nil {
		return nil, fmt.Errorf("failed to navigate to login page: %w", err)
	}
	s.currentPage = page

	// Wait for QR code to appear
	err = retry.Do(
		func() error {
			has, _, _ := page.Has(".qrcode-img")
			if !has {
				return fmt.Errorf("QR code not found")
			}
			return nil
		},
		retry.Attempts(3),
		retry.Delay(1*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to find QR code: %w", err)
	}

	// Extract QR code image
	qrElem := page.MustElement(".qrcode-img")
	qrSrc := qrElem.MustAttribute("src")

	if qrSrc == nil || *qrSrc == "" {
		logrus.Warn("QR code src attribute empty, trying alternative extraction")
		return s.extractQRAlternative(page)
	}

	qrImage := *qrSrc

	logrus.Info("Successfully extracted QR code")

	return &LoginResult{
		Phase:   PhaseQRCode,
		QRImage: qrImage,
		Message: "请使用抖音APP扫码登录",
	}, nil
}

// extractQRAlternative tries alternative QR extraction methods
func (s *LoginService) extractQRAlternative(page *rod.Page) (*LoginResult, error) {
	// Try to get QR from canvas rendering or other img elements
	qrImg := page.MustElement(".qrcode-img img")
	if qrImg != nil {
		src := qrImg.MustAttribute("src")
		if src != nil && *src != "" {
			return &LoginResult{
				Phase:   PhaseQRCode,
				QRImage: *src,
				Message: "请使用抖音APP扫码登录",
			}, nil
		}
	}

	return nil, fmt.Errorf("failed to extract QR code")
}

// WaitForLogin polls for login completion
func (s *LoginService) WaitForLogin(ctx context.Context, timeout time.Duration) (*LoginResult, error) {
	logrus.Infof("Waiting for login completion (timeout: %v)", timeout)

	if s.currentPage == nil {
		return nil, fmt.Errorf("no active page, call GetLoginQRCode first")
	}

	// Poll for login success
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(timeout):
			return &LoginResult{
				Phase:   PhaseQRCode,
				Message: "登录超时，请重新获取二维码",
			}, fmt.Errorf("login timeout")
		default:
			time.Sleep(2 * time.Second)

			// Check for login indicators
			if s.detectLoginState(s.currentPage) {
				// Save cookies
				cookieData := s.currentPage.MustCookies()
				if len(cookieData) > 0 {
					data := cookiesToJSON(cookieData)
					s.cookies.Save(data)
				}

				return &LoginResult{
					Phase:   PhaseLoggedIn,
					Success: true,
					Message: "登录成功",
				}, nil
			}

			// Check for SMS verification requirement
			hasSMS, _, _ := s.currentPage.Has("[class*='sms']")
			if hasSMS {
				return &LoginResult{
					Phase:   PhaseSMSVerify,
					NeedSMS: true,
					Message: "需要短信验证，请输入验证码",
				}, nil
			}
		}
	}
}

// HandleSMSVerification processes SMS verification code
func (s *LoginService) HandleSMSVerification(ctx context.Context, smsCode string) (*LoginResult, error) {
	logrus.Info("Handling SMS verification")

	if s.currentPage == nil {
		return nil, fmt.Errorf("no active page")
	}

	// Find SMS input field
	smsSelectors := []string{
		"input[placeholder*='验证码']",
		"input[class*='sms']",
	}

	for _, selector := range smsSelectors {
		has, _, _ := s.currentPage.Has(selector)
		if has {
			smsInput := s.currentPage.MustElement(selector)
			smsInput.MustInput(smsCode)
			time.Sleep(500 * time.Millisecond)

			// Click submit button
			s.currentPage.MustElement("button[type='submit']").MustClick()
			time.Sleep(2 * time.Second)

			// Check if login succeeded
			if s.detectLoginState(s.currentPage) {
				cookieData := s.currentPage.MustCookies()
				if len(cookieData) > 0 {
					data := cookiesToJSON(cookieData)
					s.cookies.Save(data)
				}

				return &LoginResult{
					Phase:   PhaseLoggedIn,
					Success: true,
					Message: "登录成功",
				}, nil
			}

			break
		}
	}

	return &LoginResult{
		Phase:   PhaseSMSInput,
		Message: "验证码验证失败，请重试",
	}, fmt.Errorf("SMS verification failed")
}

// DeleteCookies clears stored cookies
func (s *LoginService) DeleteCookies(ctx context.Context) error {
	logrus.Info("Deleting stored cookies")

	err := s.cookies.Delete()
	if err != nil {
		return fmt.Errorf("failed to delete cookies: %w", err)
	}

	return nil
}

// GetQRCodeBase64 returns QR code as pure base64 (no data URL prefix)
func GetQRCodeBase64(result *LoginResult) (string, error) {
	if result.QRImage == "" {
		return "", fmt.Errorf("no QR image available")
	}

	// Strip data URL prefix if present
	if strings.HasPrefix(result.QRImage, "data:image/") {
		parts := strings.SplitN(result.QRImage, ",", 2)
		if len(parts) == 2 {
			return parts[1], nil
		}
	}

	// Validate base64
	_, err := base64.StdEncoding.DecodeString(result.QRImage)
	if err != nil {
		return "", fmt.Errorf("invalid base64: %w", err)
	}

	return result.QRImage, nil
}

// cookiesToJSON converts rod cookies to JSON bytes
func cookiesToJSON(cookies []*proto.NetworkCookie) []byte {
	// Use simple map structure for JSON serialization
	var entries []map[string]interface{}
	for _, c := range cookies {
		entries = append(entries, map[string]interface{}{
			"name":     c.Name,
			"value":    c.Value,
			"domain":   c.Domain,
			"path":     c.Path,
			"expires":  c.Expires,
			"secure":   c.Secure,
			"httpOnly": c.HTTPOnly,
		})
	}

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		logrus.Warnf("Failed to marshal cookies: %v", err)
		return nil
	}
	return data
}