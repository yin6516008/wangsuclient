package wangsu

// Config SDK配置
type Config struct {
	// AccessKey 访问密钥ID
	AccessKey string
	// SecretKey 访问密钥Secret
	SecretKey string
	// EndPoint API端点地址
	EndPoint string
	// SignedHeaders 参与签名的头部，多个用分号分隔，如 "content-type;host"
	SignedHeaders string
}

// AkskConfig 内部使用的AKSK配置
type AkskConfig struct {
	AccessKey     string
	SecretKey     string
	Uri           string
	Method        string
	EndPoint      string
	SignedHeaders string
}

// PurgeRequest 刷新缓存请求（业务层）
type PurgeRequest struct {
	// Urls 要清理缓存的url集合，url的格式要求：
	// 1）URL 必须以'http://' 或 'https://' 开头
	// 2）每个url最大长度 2000 字符
	// 3）每个url所在的域名必须是在我司加速的域名
	// 4）刷新url每日不超过5000条（账号粒度可调）
	// 5）每次接口调用urls和dirs的总数不超过500条
	Urls []string `json:"urls,omitempty"`
	// Dirs 要清理缓存的目录集合，dir的格式要求：
	// 1）必须以'http://域名/'开始，以'/'结尾
	// 2）每个目录最大长度 1000 字符
	// 3）每个目录所在的域名必须是在我司加速的域名
	// 4）目录刷新默认过期，不支持目录删除
	// 5）刷新目录每日不超过500条（账号粒度可调）
	// 注意：urls和dirs不能同时为空
	Dirs []string `json:"dirs,omitempty"`
	// UrlAction 仅对入参'urls'有效，指清理url缓存要以哪种类型操作：
	// UrlActionDefault：默认值，以频道预先配置好的操作类型处理url缓存
	// UrlActionDelete：忽略频道配置里的操作类型，直接删除节点的缓存文件
	// UrlActionExpire：忽略频道配置里的操作类型，将有缓存的节点置为过期
	UrlAction string `json:"urlAction,omitempty"`
	// DirAction 指清理dir缓存要以哪种类型操作，仅对dirs元素有效：
	// DirActionDelete：忽略频道配置里的操作类型，直接删除节点的缓存目录（需要申请权限）
	// DirActionExpire：忽略频道配置里的操作类型，将有缓存的节点置为过期
	DirAction string `json:"dirAction,omitempty"`
}

// PurgeResponse 刷新缓存响应
type PurgeResponse struct {
	// Code 任务创建结果的状态码，1表示成功，0表示失败
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty" require:"true"`
	// Message 任务提交后，系统的响应消息
	Message *string `json:"Message,omitempty" xml:"Message,omitempty" require:"true"`
	// ItemId 当次提交任务的唯一标识
	ItemId *string `json:"itemId,omitempty" xml:"itemId,omitempty" require:"true"`
}

// QueryPurgeRecordsRequest 查询刷新操作记录请求（业务层）
type QueryPurgeRecordsRequest struct {
	// StartTime 任务创建开始时间，格式为yyyy-MM-dd HH:mm:ss
	// 只能查询3天之内的刷新任务
	StartTime string `json:"startTime,omitempty"`
	// EndTime 任务创建结束时间，格式为yyyy-MM-dd HH:mm:ss
	EndTime string `json:"endTime,omitempty"`
	// ItemId 任务批次唯一标识
	// 表示任务单次提交多个url时任务的唯一标识。按批次查询任务，如单次提交10条url刷新，提交成功后内容管理系统将返回一个itemId在响应消息里。
	// itemId 和 查询起止时间不能同时为空
	ItemId string `json:"itemId,omitempty"`
	// Url 需要刷新缓存的url（url类型可以是目录、正则、tag、文件），单次调用只允许输入一条url
	Url string `json:"url,omitempty"`
	// Status 任务状态，允许指定任务状态过滤，支持查询的状态有：
	// TaskStatusSuccess: 刷新成功
	// TaskStatusFailure: 刷新失败
	// TaskStatusWait: 刷新任务等待处理
	// TaskStatusRun: 刷新任务执行中
	Status string `json:"status,omitempty"`
	// PageNo 请求页数，缺省情况下，默认为1
	PageNo int32 `json:"pageNo,omitempty"`
	// PageSize 每页显示的条数，缺省情况下，默认值为20
	PageSize int32 `json:"pageSize,omitempty"`
}

// QueryPurgeRecordsResponse 查询刷新操作记录响应
type QueryPurgeRecordsResponse struct {
	// Count 总记录数
	Count int `json:"count"`
	// Code 响应状态码，1表示成功，0表示失败
	Code int `json:"Code"`
	// Message 响应消息
	Message string `json:"Message"`
	// PageNo 当前页码
	PageNo int `json:"pageNo"`
	// PageSize 每页显示的条数
	PageSize int `json:"pageSize"`
	// ResultDetail 任务详情列表
	ResultDetail []ListCdnTaskResultDetail `json:"resultDetail"`
}

// ListCdnTaskResultDetail CDN任务详情
type ListCdnTaskResultDetail struct {
	BeginTime  string `json:"beginTime"`
	CreateTime string `json:"createTime"`
	FinishTime string `json:"finishTime"`
	IsDir      int    `json:"isDir"`
	Rate       string `json:"rate"`
	Status     string `json:"status"`
	URL        string `json:"url"`
}

// HttpRequestMsg HTTP请求消息
type HttpRequestMsg struct {
	Uri           string
	Url           string
	Method        string
	Host          string
	Headers       map[string]string
	Body          string
	SignedHeaders string
}
