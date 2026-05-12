# Douyin MCP Server

抖音 MCP 服务器，让 AI 助手（Claude、Cursor 等）能够直接访问抖音并执行发布、登录等操作。

基于 [xpzouying/xiaohongshu-mcp](https://github.com/xpzouying/xiaohongshu-mcp) 架构开发。

## 功能

### MCP 工具

| 工具 | 功能 | 状态 |
|------|------|------|
| `check_login_status` | 检查登录状态 | ✅ |
| `get_login_qrcode` | 获取登录二维码 | ✅ |
| `delete_cookies` | 删除登录 cookies | ✅ |
| `publish_video` | 发布视频 | ✅ |
| `publish_image_text` | 发布图文 | ✅ |

### 特性

- HTTP MCP 协议支持（StreamableHTTPHandler）
- 二维码登录 + 短信验证支持
- Cookie 持久化存储
- 反检测措施（Stealth 模式）
- Docker 一键部署
- REST API 双端点支持

## 快速开始

### 本地运行

```bash
# 克隆项目
git clone https://github.com/your-username/douyin-mcp.git
cd douyin-mcp

# 安装依赖
go mod tidy

# 构建
go build -o douyin-mcp .

# 运行
./douyin-mcp
```

### Docker 运行

```bash
cd docker
docker-compose up -d
```

### 测试 MCP

```bash
npx @modelcontextprotocol/inspector http://localhost:18070/mcp
```

## 配置

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `ROD_BROWSER_BIN` | 自动检测 | Chrome 浏览器路径 |
| `COOKIES_PATH` | `cookies.json` | Cookie 存储路径 |
| `DY_PROXY` | 无 | HTTP 代理 |
| `DY_HEADLESS` | `true` | 无头浏览器模式 |
| `DY_PORT` | `18070` | 服务端口 |

### 命令行参数

```bash
./douyin-mcp --headless=false --port=8080 --proxy=http://127.0.0.1:7890
```

## 使用示例

### Claude Code 配置

在 `.claude/settings.json` 中添加：

```json
{
  "mcpServers": {
    "douyin": {
      "url": "http://localhost:18070/mcp"
    }
  }
}
```

### REST API

```bash
# 检查登录状态
curl http://localhost:18070/api/v1/login/status

# 获取二维码
curl -X POST http://localhost:18070/api/v1/login/qrcode

# 发布视频
curl -X POST http://localhost:18070/api/v1/publish/video \
  -H "Content-Type: application/json" \
  -d '{"video_path":"/path/to/video.mp4","title":"测试视频","tags":["测试"]}'
```

## 项目结构

```
douyin-mcp/
├── main.go                 # 入口文件
├── app_server.go           # HTTP 服务器
├── mcp_server.go           # MCP 服务器初始化
├── mcp_handlers.go         # MCP 工具处理器
├── service.go              # 业务服务层
├── routes.go               # HTTP 路由
├── configs/                # 配置管理
├── browser/                # 浏览器自动化（go-rod + stealth）
├── cookies/                # Cookie 持久化
├── douyin/                 # 抖音操作实现
│   ├── login.go            # 登录流程
│   ├── publish.go          # 发布协调
│   ├── publish_video.go    # 视频上传
│   ├── publish_image.go    # 图文上传
│   └── types.go            # 数据结构
├── pkg/humanizer/          # 人类行为模拟
├── docker/                 # Docker 配置
└── README.md
```

## 注意事项

⚠️ **使用警告**：
- 抖音有反自动化检测机制，请控制操作频率
- 建议使用代理降低风险
- 遵守抖音社区规范，避免违规内容发布
- 测试时建议先使用非重要账号

## 开发

```bash
# 开发模式（非无头浏览器）
./douyin-mcp --headless=false --debug

# 编译检查
go build

# 运行测试
go test ./...
```

## License

MIT License

## 参考

- [xpzouying/xiaohongshu-mcp](https://github.com/xpzouying/xiaohongshu-mcp)
- [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk)
- [go-rod/rod](https://github.com/go-rod/rod)
- [go-rod/stealth](https://github.com/go-rod/stealth)