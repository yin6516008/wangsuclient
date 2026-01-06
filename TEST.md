# 单元测试说明

## 环境变量配置

运行测试前，需要设置以下环境变量：

```bash
export WANGSU_ACCESS_KEY="your-access-key"
export WANGSU_SECRET_KEY="your-secret-key"
export WANGSU_ENDPOINT="open.chinanetcenter.com"  # 可选，默认为 open.chinanetcenter.com
```

## 运行测试

### 运行所有测试

```bash
go test -v ./...
```

### 运行刷新缓存测试

```bash
go test -v -run TestPurge ./purge_test.go ./purge.go ./client.go ./http.go ./auth.go ./types.go ./const.go
```

### 运行查询任务记录测试

```bash
go test -v -run TestQueryPurgeRecords ./task_test.go ./task.go ./client.go ./http.go ./auth.go ./types.go ./const.go
```

### 运行特定测试用例

```bash
# 运行刷新URL缓存测试
go test -v -run TestPurge/刷新URL缓存

# 运行按时间范围查询测试
go test -v -run TestQueryPurgeRecords/按时间范围查询
```

## 测试说明

### 刷新缓存测试 (purge_test.go)

- **刷新URL缓存**: 测试刷新URL缓存功能
- **刷新目录缓存**: 测试刷新目录缓存功能
- **参数验证-空请求**: 验证urls和dirs不能同时为空的校验
- **参数验证-无效UrlAction**: 验证UrlAction参数校验

### 查询任务记录测试 (task_test.go)

- **按时间范围查询**: 测试默认查询最近2天的记录
- **指定时间范围查询**: 测试指定时间范围查询
- **按状态查询**: 测试按任务状态查询
- **按ItemId查询**: 测试按ItemId查询（需要先执行刷新操作获取ItemId）
- **参数验证-无效Status**: 验证Status参数校验
- **参数验证-空请求**: 验证请求不能为空的校验

## 注意事项

1. 测试会实际调用网宿API，请确保：
   - 环境变量配置正确
   - 有足够的API调用配额
   - 网络连接正常

2. 如果环境变量未设置，测试会自动跳过（使用 `t.Skip()`）

3. 某些测试可能会因为网络问题或API限制而失败，这是正常的

4. 测试中使用的URL和目录是示例，请根据实际情况修改

