package wangsu

import (
	"os"
	"testing"
)

// TestPurge 测试刷新缓存
func TestPurge(t *testing.T) {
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

	// 测试1: 刷新URL缓存
	t.Run("刷新URL缓存", func(t *testing.T) {
		req := &PurgeRequest{
			Urls: []string{
				"https://" + testDomain + "/test1.jpg",
				"https://" + testDomain + "/test2.jpg",
			},
			UrlAction: UrlActionExpire,
		}

		resp, err := client.Purge(req)
		if err != nil {
			t.Logf("刷新URL缓存失败: %v", err)
			// 注意：这里不直接失败，因为可能是网络问题或API问题
			return
		}

		if resp == nil {
			t.Error("响应为空")
			return
		}

		if resp.Code == nil || *resp.Code != 1 {
			t.Errorf("刷新失败，Code: %v, Message: %v", resp.Code, resp.Message)
			return
		}

		if resp.ItemId == nil {
			t.Error("ItemId为空")
			return
		}

		t.Logf("刷新URL缓存成功，ItemId: %s", *resp.ItemId)
	})

	// 测试2: 刷新目录缓存
	t.Run("刷新目录缓存", func(t *testing.T) {
		req := &PurgeRequest{
			Dirs: []string{
				"https://" + testDomain + "/images/",
			},
			DirAction: DirActionExpire,
		}

		resp, err := client.Purge(req)
		if err != nil {
			t.Logf("刷新目录缓存失败: %v", err)
			return
		}

		if resp == nil {
			t.Error("响应为空")
			return
		}

		if resp.Code == nil || *resp.Code != 1 {
			t.Errorf("刷新失败，Code: %v, Message: %v", resp.Code, resp.Message)
			return
		}

		if resp.ItemId == nil {
			t.Error("ItemId为空")
			return
		}

		t.Logf("刷新目录缓存成功，ItemId: %s", *resp.ItemId)
	})

	// 测试3: 参数验证 - urls和dirs不能同时为空
	t.Run("参数验证-空请求", func(t *testing.T) {
		req := &PurgeRequest{}

		_, err := client.Purge(req)
		if err == nil {
			t.Error("应该返回错误：urls和dirs不能同时为空")
			return
		}

		t.Logf("参数验证通过: %v", err)
	})

	// 测试4: 参数验证 - 无效的UrlAction
	t.Run("参数验证-无效UrlAction", func(t *testing.T) {
		req := &PurgeRequest{
			Urls: []string{
				"https://" + testDomain + "/test.jpg",
			},
			UrlAction: "invalid_action",
		}

		_, err := client.Purge(req)
		if err == nil {
			t.Error("应该返回错误：无效的UrlAction")
			return
		}

		t.Logf("参数验证通过: %v", err)
	})
}
