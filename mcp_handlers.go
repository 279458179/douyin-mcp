package main

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"

	"douyin-mcp/douyin"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sirupsen/logrus"
)

// InitMCPServer initializes the MCP server with all tools
func InitMCPServer(service *DouyinService) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "douyin-mcp",
		Version: "1.0.0",
	}, nil)

	// Register all tools
	registerAllTools(server, service)

	logrus.Info("MCP server initialized")
	return server
}

// registerAllTools registers all MCP tools for Douyin
func registerAllTools(server *mcp.Server, service *DouyinService) {
	// Tool: check_login_status - no arguments
	mcp.AddTool(server, &mcp.Tool{
		Name:        "check_login_status",
		Description: "检查抖音登录状态",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		return withPanicRecoveryResult("check_login_status", func() (*mcp.CallToolResult, any, error) {
			result := service.HandleCheckLoginStatus(ctx)

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("登录状态: %s\n阶段: %s\n消息: %s",
							result.Success, result.Phase, result.Message),
					},
				},
			}, nil, nil
		})
	})

	// Tool: get_login_qrcode - no arguments
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_login_qrcode",
		Description: "获取抖音登录二维码（返回Base64图片）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		return withPanicRecoveryResult("get_login_qrcode", func() (*mcp.CallToolResult, any, error) {
			result := service.HandleGetLoginQRCode(ctx)

			if result.QRImage != "" {
				// Convert string to []byte for ImageContent
				qrData := []byte(result.QRImage)

				// If it's a data URL, extract just the base64 part
				if strings.HasPrefix(result.QRImage, "data:image/") {
					parts := strings.SplitN(result.QRImage, ",", 2)
					if len(parts) == 2 {
						qrData = []byte(parts[1])
					}
				}

				return &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.ImageContent{
							Data:     qrData,
							MIMEType: "image/png",
						},
						&mcp.TextContent{
							Text: result.Message,
						},
					},
				}, nil, nil
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("获取二维码失败: %s", result.Message),
					},
				},
			}, nil, nil
		})
	})

	// Tool: delete_cookies - no arguments
	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_cookies",
		Description: "删除抖音登录cookies，强制重新登录",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		return withPanicRecoveryResult("delete_cookies", func() (*mcp.CallToolResult, any, error) {
			message := service.HandleDeleteCookies(ctx)

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: message,
					},
				},
			}, nil, nil
		})
	})

	// Tool: publish_video - with typed arguments
	type PublishVideoArgs struct {
		VideoPath    string   `json:"video_path,required" jsonschema_description:"视频文件路径（本地路径，支持mp4/mov/avi格式）"`
		Title        string   `json:"title,required" jsonschema_description:"视频标题（最多30字）"`
		Description  string   `json:"description,omitempty" jsonschema_description:"视频描述/文案"`
		Tags         []string `json:"tags,omitempty" jsonschema_description:"视频标签"`
		Visibility   string   `json:"visibility,omitempty" jsonschema_description:"可见性设置：public/private/friends"`
		ScheduleAt   string   `json:"schedule_at,omitempty" jsonschema_description:"定时发布时间（ISO8601格式）"`
		AllowComment bool     `json:"allow_comment,omitempty" jsonschema_description:"是否允许评论"`
		AllowDuet    bool     `json:"allow_duet,omitempty" jsonschema_description:"是否允许合拍"`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "publish_video",
		Description: "发布视频到抖音（支持本地文件路径）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args PublishVideoArgs) (*mcp.CallToolResult, any, error) {
		return withPanicRecoveryResult("publish_video", func() (*mcp.CallToolResult, any, error) {
			publishReq := &douyin.PublishRequest{
				VideoPath:    args.VideoPath,
				Title:        args.Title,
				Description:  args.Description,
				Tags:         args.Tags,
				Visibility:   args.Visibility,
				ScheduleAt:   args.ScheduleAt,
				AllowComment: args.AllowComment,
				AllowDuet:    args.AllowDuet,
			}
			result := service.HandlePublishVideo(ctx, publishReq)

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("发布结果: %s\n状态: %s\n时间: %s",
							result.Message, result.Success, result.PublishAt),
					},
				},
			}, nil, nil
		})
	})

	// Tool: publish_image_text - with typed arguments
	type PublishImageTextArgs struct {
		ImagePaths   []string `json:"image_paths,required" jsonschema_description:"图片文件路径列表"`
		Title        string   `json:"title,required" jsonschema_description:"标题/文案"`
		Description  string   `json:"description,omitempty" jsonschema_description:"补充描述"`
		Tags         []string `json:"tags,omitempty" jsonschema_description:"标签列表"`
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "publish_image_text",
		Description: "发布图文内容到抖音（支持多图片）",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args PublishImageTextArgs) (*mcp.CallToolResult, any, error) {
		return withPanicRecoveryResult("publish_image_text", func() (*mcp.CallToolResult, any, error) {
			publishReq := &douyin.PublishRequest{
				Title:       args.Title,
				Description: args.Description,
				Visibility:  "public",
			}

			// Convert image_paths
			if len(args.ImagePaths) > 0 {
				publishReq.VideoPath = args.ImagePaths[0]
				if len(args.ImagePaths) > 1 {
					publishReq.Tags = append(publishReq.Tags, "images:"+strings.Join(args.ImagePaths[1:], ","))
				}
			}
			publishReq.Tags = append(publishReq.Tags, args.Tags...)

			result := service.HandlePublishImageText(ctx, publishReq)

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("发布结果: %s\n状态: %s\n时间: %s",
							result.Message, result.Success, result.PublishAt),
					},
				},
			}, nil, nil
		})
	})
}

// withPanicRecoveryResult wraps handler with panic recovery
func withPanicRecoveryResult(toolName string, handler func() (*mcp.CallToolResult, any, error)) (*mcp.CallToolResult, any, error) {
	defer func() {
		if r := recover(); r != nil {
			logrus.Errorf("Tool %s panicked: %v\nStack: %s", toolName, r, debug.Stack())
		}
	}()

	result, data, err := handler()
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("Error: %v", err),
				},
			},
		}, nil, nil
	}

	return result, data, nil
}