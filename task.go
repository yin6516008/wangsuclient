package wangsu

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const (
	// QueryTaskUri 查询刷新操作记录接口URI
	QueryTaskUri = "/ccm/purge/ItemIdQuery"
)

// QueryPurgeRecords 查询刷新操作记录（严格按照文档实现，统一接口）
func (c *Client) QueryPurgeRecords(req *QueryPurgeRecordsRequest) (*QueryPurgeRecordsResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	// 构建API请求结构
	apiRequest := map[string]interface{}{}

	// 设置查询参数
	if req.StartTime != "" {
		apiRequest["startTime"] = req.StartTime
	}
	if req.EndTime != "" {
		apiRequest["endTime"] = req.EndTime
	}
	if req.ItemId != "" {
		apiRequest["itemId"] = req.ItemId
	}
	if req.Url != "" {
		apiRequest["url"] = req.Url
	}
	if req.Status != "" {
		// 验证Status
		if req.Status != TaskStatusSuccess && req.Status != TaskStatusFailure && req.Status != TaskStatusWait && req.Status != TaskStatusRun {
			return nil, fmt.Errorf("invalid status: %s, must be one of: %s, %s, %s, %s", req.Status, TaskStatusSuccess, TaskStatusFailure, TaskStatusWait, TaskStatusRun)
		}
		apiRequest["status"] = req.Status
	}
	if req.PageNo > 0 {
		apiRequest["pageNo"] = req.PageNo
	}
	if req.PageSize > 0 {
		apiRequest["pageSize"] = req.PageSize
	}

	// 验证：itemId 和 查询起止时间不能同时为空
	if req.ItemId == "" && req.StartTime == "" && req.EndTime == "" && req.Url == "" && req.Status == "" {
		// 如果没有指定任何查询条件，默认查询最近2天
		twoDaysAgo := time.Now().AddDate(0, 0, -2)
		startTime := time.Date(
			twoDaysAgo.Year(),
			twoDaysAgo.Month(),
			twoDaysAgo.Day(),
			0, 0, 0, 0,
			twoDaysAgo.Location(),
		).Format("2006-01-02 15:04:05")
		endTime := time.Now().Format("2006-01-02 15:04:05")
		apiRequest["startTime"] = startTime
		apiRequest["endTime"] = endTime
	}

	body, err := c.invokeAPI(QueryTaskUri, "POST", apiRequest)
	if err != nil {
		return nil, err
	}

	var res QueryPurgeRecordsResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if res.Code == 1 {
		return &res, nil
	}

	// 返回详细的错误信息
	errorMsg := string(body)
	if res.Message != "" {
		errorMsg = res.Message
	}
	return nil, fmt.Errorf("query failed: %s", errorMsg)
}
