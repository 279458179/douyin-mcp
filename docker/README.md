# Douyin MCP Server - Docker Deployment

## Quick Start

```bash
# Build and run
cd docker
docker-compose up -d

# Check logs
docker-compose logs -f douyin-mcp

# Stop
docker-compose down
```

## Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `ROD_BROWSER_BIN` | `/usr/bin/google-chrome` | Chrome binary path |
| `COOKIES_PATH` | `/app/data/cookies.json` | Cookie storage path |
| `DY_HEADLESS` | `true` | Headless browser mode |
| `DY_PROXY` | None | HTTP proxy URL |

### Volumes

| Path | Purpose |
|------|---------|
| `/app/data` | Cookie and session storage |
| `/app/videos` | Video files for publishing |
| `/app/images` | Image files for image-text posts |

## Usage

### MCP Endpoint

Connect to MCP at: `http://localhost:18070/mcp`

### REST API

```bash
# Check login status
curl http://localhost:18070/api/v1/login/status

# Get login QR code
curl -X POST http://localhost:18070/api/v1/login/qrcode

# Delete cookies
curl -X DELETE http://localhost:18070/api/v1/cookies

# Publish video
curl -X POST http://localhost:18070/api/v1/publish/video \
  -H "Content-Type: application/json" \
  -d '{"video_path":"/app/videos/myvideo.mp4","title":"测试视频"}'
```

### Test with MCP Inspector

```bash
npx @modelcontextprotocol/inspector http://localhost:18070/mcp
```

## Configure in Claude Code

Add to `.claude/settings.json`:

```json
{
  "mcpServers": {
    "douyin": {
      "url": "http://localhost:18070/mcp"
    }
  }
}
```

## Troubleshooting

### Chrome not found

Ensure Chrome is installed:
```bash
docker exec -it douyin-mcp google-chrome --version
```

### Memory issues

Increase memory limit in docker-compose.yml:
```yaml
deploy:
  resources:
    limits:
      memory: 4G
```

### Font issues

The Dockerfile includes Chinese fonts. If characters don't render:
```bash
docker exec -it douyin-mcp fc-list :lang=zh
```

## Remote Chrome (Optional)

For better performance, use a separate Chrome container:

```yaml
services:
  chrome:
    image: browserless/chrome:latest
    ports:
      - "3000:3000"
  
  douyin-mcp:
    environment:
      - ROD_BROWSER_BIN=ws://chrome:3000
```