package main

// This file provides MCP server setup documentation
// Actual implementation is in mcp_handlers.go

// MCP Server Setup:
// - Uses github.com/modelcontextprotocol/go-sdk/mcp
// - Implements StreamableHTTP transport for HTTP endpoint
// - Registers 5 tools for Douyin operations