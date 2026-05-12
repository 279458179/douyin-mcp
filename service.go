package main

import (
	"context"
	"fmt"
	"sync"

	"douyin-mcp/browser"
	"douyin-mcp/configs"
	"douyin-mcp/cookies"
	"douyin-mcp/douyin"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
)

// DouyinService orchestrates browser and Douyin operations
type DouyinService struct {
	browser     *browser.DouyinBrowser
	cookies     cookies.Cookier
	login       *douyin.LoginService
	publisher   *douyin.PublishService

	mu          sync.Mutex
	currentPage *rod.Page
}

// NewDouyinService creates a new DouyinService
func NewDouyinService() (*DouyinService, error) {
	logrus.Info("Creating DouyinService")

	// Create browser
	br, err := browser.New(
		browser.WithHeadless(configs.IsHeadless()),
		browser.WithBinPath(configs.GetBrowserBin()),
		browser.WithProxy(configs.GetProxy()),
	)
	if err != nil {
		return nil, err
	}

	// Create cookie manager
	ck := cookies.NewFileCookies()

	// Create login service
	loginSvc := douyin.NewLoginServiceWithBrowser(br, ck)

	// Create publish service
	publishSvc := douyin.NewPublishServiceWithBrowser(br, ck)

	return &DouyinService{
		browser:   br,
		cookies:   ck,
		login:     loginSvc,
		publisher: publishSvc,
	}, nil
}

// Close closes all resources
func (s *DouyinService) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.currentPage != nil {
		s.currentPage.Close()
	}

	return s.browser.Close()
}

// HandleCheckLoginStatus handles check_login_status tool
func (s *DouyinService) HandleCheckLoginStatus(ctx context.Context) *douyin.LoginResult {
	result, err := s.login.CheckLoginStatus(ctx)
	if err != nil {
		logrus.Errorf("Check login status failed: %v", err)
		return &douyin.LoginResult{
			Phase:   douyin.PhaseQRCode,
			Message: fmt.Sprintf("检查失败: %v", err),
		}
	}
	return result
}

// HandleGetLoginQRCode handles get_login_qrcode tool
func (s *DouyinService) HandleGetLoginQRCode(ctx context.Context) *douyin.LoginResult {
	result, err := s.login.GetLoginQRCode(ctx)
	if err != nil {
		logrus.Errorf("Get login QR code failed: %v", err)
		return &douyin.LoginResult{
			Phase:   douyin.PhaseQRCode,
			Message: fmt.Sprintf("获取二维码失败: %v", err),
		}
	}
	return result
}

// HandleDeleteCookies handles delete_cookies tool
func (s *DouyinService) HandleDeleteCookies(ctx context.Context) string {
	err := s.login.DeleteCookies(ctx)
	if err != nil {
		return fmt.Sprintf("删除cookies失败: %v", err)
	}
	return "cookies已删除，请重新登录"
}

// HandlePublishVideo handles publish_video tool
func (s *DouyinService) HandlePublishVideo(ctx context.Context, req *douyin.PublishRequest) *douyin.PublishResult {
	result, err := s.publisher.PublishVideo(ctx, req)
	if err != nil {
		logrus.Errorf("Publish video failed: %v", err)
		return &douyin.PublishResult{
			Success: false,
			Message: fmt.Sprintf("发布失败: %v", err),
		}
	}
	return result
}

// HandlePublishImageText handles publish_image_text tool
func (s *DouyinService) HandlePublishImageText(ctx context.Context, req *douyin.PublishRequest) *douyin.PublishResult {
	result, err := s.publisher.PublishImageText(ctx, req)
	if err != nil {
		logrus.Errorf("Publish image-text failed: %v", err)
		return &douyin.PublishResult{
			Success: false,
			Message: fmt.Sprintf("发布失败: %v", err),
		}
	}
	return result
}