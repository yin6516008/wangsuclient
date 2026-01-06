package wangsu

const (
	// ApplicationJson 应用JSON内容类型
	ApplicationJson = "application/json;charset=UTF-8"
	// HeadSignAccessKey 访问密钥头部
	HeadSignAccessKey = "x-cnc-accessKey"
	// HeadSignTimeStamp 时间戳头部
	HeadSignTimeStamp = "x-cnc-timestamp"
	// HeadSignAlgorithm 签名算法
	HeadSignAlgorithm = "CNC-HMAC-SHA256"
	// XCncAuthMethod 认证方法头部
	XCncAuthMethod = "x-cnc-auth-method"
	// Authorization 授权头部
	Authorization = "Authorization"
	// ContentType 内容类型头部
	ContentType = "Content-Type"
	// AKSK 认证方法
	AKSK = "AKSK"
	// Accept 接受头部
	Accept = "Accept"

	// UrlActionDefault URL清理操作类型：使用域名配置的操作类型
	UrlActionDefault = "default"
	// UrlActionDelete URL清理操作类型：直接删除缓存文件
	UrlActionDelete = "delete"
	// UrlActionExpire URL清理操作类型：将缓存置为过期
	UrlActionExpire = "expire"

	// DirActionDelete 目录清理操作类型：直接删除缓存目录
	DirActionDelete = "delete"
	// DirActionExpire 目录清理操作类型：将缓存置为过期
	DirActionExpire = "expire"

	// TaskStatusSuccess 任务状态：成功
	TaskStatusSuccess = "success"
	// TaskStatusFailure 任务状态：失败
	TaskStatusFailure = "failure"
	// TaskStatusWait 任务状态：等待处理
	TaskStatusWait = "wait"
	// TaskStatusRun 任务状态：执行中
	TaskStatusRun = "run"
)
