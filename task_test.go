package wangsu

import (
	"os"
	"testing"
	"time"
)

// TestQueryPurgeRecords 测试查询刷新操作记录
func TestQueryPurgeRecords(t *testing.T) {
	// 从环境变量获取AK和SK
	accessKey := os.Getenv("WANGSU_ACCESS_KEY")
	secretKey := os.Getenv("WANGSU_SECRET_KEY")
	endPoint := os.Getenv("WANGSU_ENDPOINT")

	// 如果环境变量未设置，停止测试
	if accessKey == "" {
		t.Fatal("测试失败：未设置环境变量 WANGSU_ACCESS_KEY")
	}
	if secretKey == "" {
		t.Fatal("测试失败：未设置环境变量 WANGSU_SECRET_KEY")
	}

	// 设置默认的Endpoint
	if endPoint == "" {
		endPoint = "open.chinanetcenter.com"
	}

	// 从环境变量获取测试域名
	testDomain := os.Getenv("WANGSU_TEST_DOMAIN")
	if testDomain == "" {
		testDomain = "example.com"
	}

	// 创建客户端
	config := Config{
		AccessKey: accessKey,
		SecretKey: secretKey,
		EndPoint:  endPoint,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}

	// 测试1: 按时间范围查询（默认查询最近2天）
	t.Run("按时间范围查询", func(t *testing.T) {
		req := &QueryPurgeRecordsRequest{
			// StartTime 和 EndTime 为空时，默认查询最近2天
		}

		resp, err := client.QueryPurgeRecords(req)
		if err != nil {
			t.Logf("查询失败: %v", err)
			return
		}

		if resp == nil {
			t.Error("响应为空")
			return
		}

		if resp.Code != 1 {
			t.Errorf("查询失败，Code: %d, Message: %s", resp.Code, resp.Message)
			return
		}

		t.Logf("查询成功，共找到 %d 条记录，当前页: %d，每页: %d", resp.Count, resp.PageNo, resp.PageSize)
		if len(resp.ResultDetail) > 0 {
			t.Logf("第一条记录: URL=%s, Status=%s, CreateTime=%s", resp.ResultDetail[0].URL, resp.ResultDetail[0].Status, resp.ResultDetail[0].CreateTime)
		}
	})

	// 测试2: 指定时间范围查询
	t.Run("指定时间范围查询", func(t *testing.T) {
		// 查询最近1天的记录
		now := time.Now()
		oneDayAgo := now.AddDate(0, 0, -1)

		req := &QueryPurgeRecordsRequest{
			StartTime: oneDayAgo.Format("2006-01-02 15:04:05"),
			EndTime:   now.Format("2006-01-02 15:04:05"),
			PageNo:    1,
			PageSize:  20,
		}

		resp, err := client.QueryPurgeRecords(req)
		if err != nil {
			t.Logf("查询失败: %v", err)
			return
		}

		if resp == nil {
			t.Error("响应为空")
			return
		}

		if resp.Code != 1 {
			t.Errorf("查询失败，Code: %d, Message: %s", resp.Code, resp.Message)
			return
		}

		t.Logf("查询成功，共找到 %d 条记录", resp.Count)
	})

	// 测试3: 按状态查询
	t.Run("按状态查询", func(t *testing.T) {
		req := &QueryPurgeRecordsRequest{
			Status:   TaskStatusSuccess,
			PageNo:   1,
			PageSize: 10,
		}

		resp, err := client.QueryPurgeRecords(req)
		if err != nil {
			t.Logf("查询失败: %v", err)
			return
		}

		if resp == nil {
			t.Error("响应为空")
			return
		}

		if resp.Code != 1 {
			t.Errorf("查询失败，Code: %d, Message: %s", resp.Code, resp.Message)
			return
		}

		t.Logf("查询成功状态的任务，共找到 %d 条记录", resp.Count)
	})

	// 测试4: 按ItemId查询（需要先有一个ItemId）
	t.Run("按ItemId查询", func(t *testing.T) {
		// 先刷新一个URL获取ItemId
		purgeReq := &PurgeRequest{
			Urls: []string{
				"https://" + testDomain + "/test_query.jpg",
			},
			UrlAction: UrlActionExpire,
		}

		purgeResp, err := client.Purge(purgeReq)
		if err != nil {
			t.Skipf("跳过测试：无法获取ItemId，刷新失败: %v", err)
			return
		}

		if purgeResp.ItemId == nil {
			t.Skip("跳过测试：ItemId为空")
			return
		}

		// 使用获取到的ItemId查询
		req := &QueryPurgeRecordsRequest{
			ItemId: *purgeResp.ItemId,
		}

		resp, err := client.QueryPurgeRecords(req)
		if err != nil {
			t.Logf("查询失败: %v", err)
			return
		}

		if resp == nil {
			t.Error("响应为空")
			return
		}

		if resp.Code != 1 {
			t.Errorf("查询失败，Code: %d, Message: %s", resp.Code, resp.Message)
			return
		}

		t.Logf("按ItemId查询成功，共找到 %d 条记录", resp.Count)
	})

	// 测试5: 参数验证 - 无效的Status
	t.Run("参数验证-无效Status", func(t *testing.T) {
		req := &QueryPurgeRecordsRequest{
			Status: "invalid_status",
		}

		_, err := client.QueryPurgeRecords(req)
		if err == nil {
			t.Error("应该返回错误：无效的Status")
			return
		}

		t.Logf("参数验证通过: %v", err)
	})

	// 测试6: 参数验证 - 空请求
	t.Run("参数验证-空请求", func(t *testing.T) {
		req := (*QueryPurgeRecordsRequest)(nil)

		_, err := client.QueryPurgeRecords(req)
		if err == nil {
			t.Error("应该返回错误：请求不能为空")
			return
		}

		t.Logf("参数验证通过: %v", err)
	})
}
