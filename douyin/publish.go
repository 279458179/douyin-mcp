package douyin

import (
	"context"
	"fmt"
	"time"

	"douyin-mcp/browser"
	"douyin-mcp/cookies"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
)

// PublishService handles video/image publishing operations
type PublishService struct {
	browser     *browser.DouyinBrowser
	cookies     cookies.Cookier
	currentPage *rod.Page
}

// NewPublishService creates a new publish service
func NewPublishService() (*PublishService, error) {
	br, err := browser.New()
	if err != nil {
		return nil, err
	}

	return &PublishService{
		browser: br,
		cookies: cookies.NewFileCookies(),
	}, nil
}

// NewPublishServiceWithBrowser creates publish service with existing browser
func NewPublishServiceWithBrowser(br *browser.DouyinBrowser, ck cookies.Cookier) *PublishService {
	return &PublishService{
		browser: br,
		cookies: ck,
	}
}

// Close closes the publish service
func (s *PublishService) Close() error {
	if s.currentPage != nil {
		s.currentPage.Close()
	}
	return nil
}

// PublishVideo uploads and publishes a video (placeholder implementation)
func (s *PublishService) PublishVideo(ctx context.Context, req *PublishRequest) (*PublishResult, error) {
	logrus.Infof("Publishing video: %s", req.VideoPath)

	// Placeholder - actual implementation requires:
	// 1. Navigate to creator.douyin.com/publish
	// 2. Handle file upload via file chooser
	// 3. Fill metadata (title, description, tags)
	// 4. Click publish button

	return &PublishResult{
		Success:   false,
		Message:   "视频发布功能待实现 - 需要实际测试抖音上传流程",
		PublishAt: time.Now(),
	}, fmt.Errorf("publish_video not implemented yet")
}

// PublishImageText uploads and publishes image-text content (placeholder implementation)
func (s *PublishService) PublishImageText(ctx context.Context, req *PublishRequest) (*PublishResult, error) {
	logrus.Infof("Publishing image-text content")

	// Placeholder - actual implementation similar to video

	return &PublishResult{
		Success:   false,
		Message:   "图文发布功能待实现 - 需要实际测试抖音上传流程",
		PublishAt: time.Now(),
	}, fmt.Errorf("publish_image_text not implemented yet")
}