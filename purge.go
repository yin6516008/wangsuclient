package wangsu

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	// PurgeUri 刷新缓存接口URI
	PurgeUri = "/ccm/purge/ItemIdReceiver"
	// MaxURLsPerRequest 每次请求最大URL数量
	MaxURLsPerRequest = 500
	// MaxURLLength 单个URL最大长度
	MaxURLLength = 2000
	// MaxDirLength 单个目录最大长度
	MaxDirLength = 1000
)

// Purge 刷新缓存（按照文档实现，统一接口）
func (c *Client) Purge(req *PurgeRequest) (*PurgeResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	// 验证urls和dirs不能同时为空
	if len(req.Urls) == 0 && len(req.Dirs) == 0 {
		return nil, errors.New("urls and dirs cannot be empty at the same time")
	}

	// 验证总数不超过限制
	totalCount := len(req.Urls) + len(req.Dirs)
	if totalCount > MaxURLsPerRequest {
		return nil, fmt.Errorf("total count of urls and dirs exceeds maximum limit: %d", MaxURLsPerRequest)
	}

	// 转换URLs
	var urlPtrs []*string
	if len(req.Urls) > 0 {
		for i, url := range req.Urls {
			if len(url) == 0 {
				return nil, fmt.Errorf("url at index %d cannot be empty", i)
			}
			if len(url) > MaxURLLength {
				return nil, fmt.Errorf("url at index %d exceeds maximum length: %d", i, MaxURLLength)
			}
			if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
				return nil, fmt.Errorf("url at index %d must start with http:// or https://", i)
			}
			urlPtr := url
			urlPtrs = append(urlPtrs, &urlPtr)
		}

		// 验证UrlAction
		if req.UrlAction != "" && req.UrlAction != UrlActionDefault && req.UrlAction != UrlActionDelete && req.UrlAction != UrlActionExpire {
			return nil, fmt.Errorf("invalid urlAction: %s, must be one of: %s, %s, %s", req.UrlAction, UrlActionDefault, UrlActionDelete, UrlActionExpire)
		}
	}

	// 转换Dirs
	var dirPtrs []*string
	if len(req.Dirs) > 0 {
		for i, dir := range req.Dirs {
			if len(dir) == 0 {
				return nil, fmt.Errorf("dir at index %d cannot be empty", i)
			}
			if len(dir) > MaxDirLength {
				return nil, fmt.Errorf("dir at index %d exceeds maximum length: %d", i, MaxDirLength)
			}
			if !strings.HasPrefix(dir, "http://") && !strings.HasPrefix(dir, "https://") {
				return nil, fmt.Errorf("dir at index %d must start with http:// or https://", i)
			}
			if !strings.HasSuffix(dir, "/") {
				return nil, fmt.Errorf("dir at index %d must end with /", i)
			}
			// 验证格式：必须以 http://域名/ 开始
			parts := strings.Split(strings.TrimPrefix(strings.TrimPrefix(dir, "http://"), "https://"), "/")
			if len(parts) < 2 || parts[0] == "" {
				return nil, fmt.Errorf("dir at index %d must be in format: http://domain/path/", i)
			}
			dirPtr := dir
			dirPtrs = append(dirPtrs, &dirPtr)
		}

		// 验证DirAction
		if req.DirAction != "" && req.DirAction != DirActionDelete && req.DirAction != DirActionExpire {
			return nil, fmt.Errorf("invalid dirAction: %s, must be one of: %s, %s", req.DirAction, DirActionDelete, DirActionExpire)
		}
	}

	// 构建API请求结构（直接构建，无需单独类型）
	apiRequest := map[string]interface{}{
		"urls": urlPtrs,
		"dirs": dirPtrs,
	}

	if len(req.Urls) > 0 && req.UrlAction != "" {
		apiRequest["urlAction"] = req.UrlAction
	}

	if len(req.Dirs) > 0 && req.DirAction != "" {
		apiRequest["dirAction"] = req.DirAction
	}

	body, err := c.invokeAPI(PurgeUri, "POST", apiRequest)
	if err != nil {
		return nil, err
	}

	var res PurgeResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if res.Code != nil && *res.Code == 1 {
		return &res, nil
	}

	// 返回详细的错误信息
	errorMsg := string(body)
	if res.Message != nil {
		errorMsg = *res.Message
	}
	return &res, fmt.Errorf("refresh failed: %s", errorMsg)
}
