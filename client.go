package wangsu

import (
	"errors"
)

// Client 网宿CDN客户端
type Client struct {
	config *Config
}

// NewClient 创建新的网宿CDN客户端
func NewClient(config Config) (*Client, error) {
	if config.AccessKey == "" {
		return nil, errors.New("AccessKey is required")
	}
	if config.SecretKey == "" {
		return nil, errors.New("SecretKey is required")
	}
	if config.EndPoint == "" {
		return nil, errors.New("EndPoint is required")
	}

	// 设置默认值
	if config.SignedHeaders == "" {
		config.SignedHeaders = "content-type;host"
	}

	return &Client{
		config: &config,
	}, nil
}
