package wangsu

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// getSignature 生成签名
func getSignature(requestMsg HttpRequestMsg, secretKey string, timeStamp string) string {
	var bodyStr = requestMsg.Body
	if len(requestMsg.Body) == 0 || "GET" == requestMsg.Method {
		bodyStr = ""
	}
	hashedRequestPayload := hmacSha256(bodyStr)
	canonicalRequest := requestMsg.Method + "\n" +
		getRequestUri(requestMsg) + "\n" +
		getQueryString(requestMsg) + "\n" +
		getCanonicalHeaders(requestMsg.Headers, requestMsg.SignedHeaders) + "\n" +
		getSignedHeaders(requestMsg.SignedHeaders) + "\n" +
		hashedRequestPayload
	stringToSign := HeadSignAlgorithm + "\n" + timeStamp + "\n" + hmacSha256(canonicalRequest)
	return hmac256(secretKey, stringToSign)
}

// hmac256 HMAC-SHA256签名
func hmac256(secretKey string, stringToSign string) string {
	value := []byte(secretKey)
	key := hmac.New(sha256.New, value)
	key.Write([]byte(stringToSign))
	result := hex.EncodeToString(key.Sum(nil))
	return strings.ToLower(result)
}

// getCanonicalHeaders 获取规范化头部
func getCanonicalHeaders(headerMap map[string]string, signedHeaders string) string {
	keys := strings.Split(signedHeaders, ";")
	var headers = make(map[string]string)
	for k, v := range headerMap {
		headers[strings.ToLower(k)] = v
	}
	var build strings.Builder
	for i := 0; i < len(keys); i++ {
		build.WriteString(keys[i])
		build.WriteString(":")
		build.WriteString(strings.ToLower(headers[keys[i]]))
		build.WriteString("\n")
	}
	return build.String()
}

// getRequestUri 获取请求URI
func getRequestUri(requestMsg HttpRequestMsg) string {
	indexOfQueryStringSeparator := strings.Index(requestMsg.Uri, "?")
	if indexOfQueryStringSeparator == -1 {
		return requestMsg.Uri
	}
	return string([]rune(requestMsg.Uri)[:indexOfQueryStringSeparator])
}

// getQueryString 获取URI参数
func getQueryString(requestMsg HttpRequestMsg) string {
	indexOfQueryStringSeparator := strings.Index(requestMsg.Uri, "?")
	if "POST" == requestMsg.Method || indexOfQueryStringSeparator == -1 {
		return ""
	}
	s, err := url.QueryUnescape(requestMsg.Uri[indexOfQueryStringSeparator+1 : len(requestMsg.Uri)])
	if err != nil {
		return ""
	}
	return s
}

// hmacSha256 SHA256哈希
func hmacSha256(str string) string {
	hash := sha256.New()
	hash.Write([]byte(str))
	hashCode := hash.Sum(nil)
	result := hex.EncodeToString(hashCode)
	return strings.ToLower(result)
}

// genAuthorization 生成授权头
func genAuthorization(accessKey string, signedHeaders string, signature string) string {
	var build strings.Builder
	build.WriteString(HeadSignAlgorithm)
	build.WriteString(" ")
	build.WriteString("Credential=")
	build.WriteString(accessKey)
	build.WriteString(", ")
	build.WriteString("SignedHeaders=")
	build.WriteString(signedHeaders)
	build.WriteString(", ")
	build.WriteString("Signature=")
	build.WriteString(signature)
	return build.String()
}

// getSignedHeaders 获取签名头部
func getSignedHeaders(signedHeaders string) string {
	if len(signedHeaders) == 0 {
		return "content-type;host"
	}
	headers := strings.Split(strings.ToLower(signedHeaders), ";")
	sort.Strings(headers)
	return strings.Join(headers, ";")
}

// getCurrentTimeSeconds 获取当前时间戳（秒）
func getCurrentTimeSeconds() string {
	timeStamp := time.Now().UTC().Unix()
	return strconv.FormatInt(timeStamp, 10)
}

