# 网宿CDN SDK

这是一个标准的网宿CDN SDK，提供了刷新缓存和查询任务的功能。

## 功能特性

- ✅ CDN缓存刷新（URL和目录）
- ✅ 任务查询（按时间、ItemId、URL、状态等）
- ✅ 自动签名认证
- ✅ 清晰的API接口

## 安装

```bash
go get github.com/wangsuclient
```

## 快速开始

### 1. 创建客户端

```go
package main

import (
    "fmt"
    "github.com/wangsuclient"
)

func main() {
    config := wangsu.Config{
        AccessKey: "your-access-key",
        SecretKey: "your-secret-key",
        EndPoint:  "api.wangsu.com",
    }
    
    client, err := wangsu.NewClient(config)
    if err != nil {
        panic(err)
    }
    
    // 使用客户端...
}
```

### 2. 刷新URL缓存

```go
// 刷新单个或多个URL
req := &wangsu.RefreshURLsRequest{
    Urls: []string{
        "https://example.com/image1.jpg",
        "https://example.com/image2.jpg",
    },
    UrlAction: "delete",
}

response, err := client.RefreshURLs(req)
if err != nil {
    fmt.Printf("刷新失败: %v\n", err)
    return
}

fmt.Printf("刷新成功，ItemId: %s\n", *response.ItemId)
```

### 3. 刷新目录缓存

```go
// 刷新目录
req := &wangsu.RefreshDirsRequest{
    Dirs: []string{
        "https://example.com/images/",
    },
    DirAction: "expire",
}

response, err := client.RefreshDirs(req)
if err != nil {
    fmt.Printf("刷新失败: %v\n", err)
    return
}

fmt.Printf("刷新成功，ItemId: %s\n", *response.ItemId)
```

### 4. 查询任务列表

```go
// 查询最近2天的任务（默认）
req := &wangsu.ListTasksRequest{
    // StartTime 和 EndTime 为空时，默认查询最近2天
}

tasks, err := client.ListTasks(req)
if err != nil {
    fmt.Printf("查询失败: %v\n", err)
    return
}

fmt.Printf("共找到 %d 个任务\n", tasks.Count)
for _, task := range tasks.ResultDetail {
    fmt.Printf("URL: %s, 状态: %s\n", task.URL, task.Status)
}
```

### 5. 根据ItemId查询任务

```go
req := &wangsu.QueryTaskByItemIdRequest{
    ItemId: "your-item-id",
}

tasks, err := client.QueryTaskByItemId(req)
if err != nil {
    fmt.Printf("查询失败: %v\n", err)
    return
}

for _, task := range tasks.ResultDetail {
    fmt.Printf("URL: %s, 状态: %s\n", task.URL, task.Status)
}
```

### 6. 根据状态查询任务

```go
// 查询成功状态的任务
req := &wangsu.QueryTaskByStatusRequest{
    Status:   "success",
    PageNo:   1,
    PageSize: 20,
}

tasks, err := client.QueryTaskByStatus(req)
if err != nil {
    fmt.Printf("查询失败: %v\n", err)
    return
}

for _, task := range tasks.ResultDetail {
    fmt.Printf("URL: %s, 状态: %s\n", task.URL, task.Status)
}
```

## API文档

### Client 方法

#### RefreshURLs
刷新URL缓存

```go
func (c *Client) RefreshURLs(req *RefreshURLsRequest) (*PurgeResponse, error)
```

请求参数 `RefreshURLsRequest`:
- `Urls []string`: 需要刷新的URL列表
- `UrlAction string`: 操作类型，可选值：
  - `"default"`: 使用域名配置的操作类型（默认）
  - `"delete"`: 直接删除缓存文件
  - `"expire"`: 将缓存置为过期

#### RefreshDirs
刷新目录缓存

```go
func (c *Client) RefreshDirs(req *RefreshDirsRequest) (*PurgeResponse, error)
```

请求参数 `RefreshDirsRequest`:
- `Dirs []string`: 需要刷新的目录列表（必须以 `http://域名/` 开始，以 `/` 结尾）
- `DirAction string`: 操作类型，可选值：
  - `"expire"`: 将缓存置为过期（默认）
  - `"delete"`: 直接删除缓存目录（需要申请权限）

#### ListTasks
查询任务列表

```go
func (c *Client) ListTasks(req *ListTasksRequest) (*ListTasksResponse, error)
```

请求参数 `ListTasksRequest`:
- `StartTime string`: 开始时间，格式为 `yyyy-MM-dd HH:mm:ss`，如果为空则查询最近2天
- `EndTime string`: 结束时间，格式为 `yyyy-MM-dd HH:mm:ss`，如果为空则使用当前时间

#### QueryTaskByItemId
根据ItemId查询任务

```go
func (c *Client) QueryTaskByItemId(req *QueryTaskByItemIdRequest) (*ListTasksResponse, error)
```

请求参数 `QueryTaskByItemIdRequest`:
- `ItemId string`: 任务批次唯一标识

#### QueryTaskByURL
根据URL查询任务

```go
func (c *Client) QueryTaskByURL(req *QueryTaskByURLRequest) (*ListTasksResponse, error)
```

请求参数 `QueryTaskByURLRequest`:
- `Url string`: 需要查询的URL

#### QueryTaskByStatus
根据状态查询任务

```go
func (c *Client) QueryTaskByStatus(req *QueryTaskByStatusRequest) (*ListTasksResponse, error)
```

请求参数 `QueryTaskByStatusRequest`:
- `Status string`: 任务状态，可选值：`"success"`, `"failure"`, `"wait"`, `"run"`
- `PageNo int32`: 页码，从1开始
- `PageSize int32`: 每页数量

## 注意事项

1. URL刷新每日不超过5000条（账号粒度可调）
2. 每次接口调用urls和dirs的总数不超过500条
3. 目录刷新默认过期，不支持目录删除（需要申请权限）
4. 只能查询3天之内的刷新任务
5. URL必须以 `http://` 或 `https://` 开头
6. 目录必须以 `http://域名/` 开始，以 `/` 结尾

## 许可证

MIT

