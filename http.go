package wangsu

import (
	"encoding/json"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

// TransferRequestMsg 转换请求消息
func TransferRequestMsg(config AkskConfig) HttpRequestMsg {
	var requestMsg = HttpRequestMsg{Headers: map[string]string{}}
	requestMsg.Uri = config.Uri
	requestMsg.Method = config.Method
	if len(config.EndPoint) == 0 || "{endPoint}" == config.EndPoint {
		log.Fatal("endPoint is required.")
	} else {
		requestMsg.Host = config.EndPoint
		requestMsg.Url = "https://" + config.EndPoint + config.Uri
	}
	requestMsg.SignedHeaders = getSignedHeaders(config.SignedHeaders)
	return requestMsg
}

// Invoke 调用API
func Invoke(config AkskConfig, jsonStr string) ([]byte, error) {
	var requestMsg = TransferRequestMsg(config)

	if config.Method == "POST" || config.Method == "PUT" || config.Method == "PATCH" || config.Method == "DELETE" {
		requestMsg.Body = jsonStr
	}

	timeStamp := getCurrentTimeSeconds()
	requestMsg.Headers[HeadSignTimeStamp] = timeStamp
	requestMsg.Headers["Host"] = requestMsg.Host
	requestMsg.Headers[ContentType] = ApplicationJson
	requestMsg.Headers[Accept] = ApplicationJson
	requestMsg.Headers[HeadSignAccessKey] = config.AccessKey
	requestMsg.Headers[XCncAuthMethod] = AKSK
	signature := getSignature(requestMsg, config.SecretKey, timeStamp)
	requestMsg.Headers[Authorization] = genAuthorization(config.AccessKey, requestMsg.SignedHeaders, signature)

	return Call(requestMsg)
}

// Call 执行HTTP请求
func Call(requestMsg HttpRequestMsg) ([]byte, error) {
	client := &http.Client{}
	req, err := http.NewRequest(requestMsg.Method, requestMsg.Url, strings.NewReader(requestMsg.Body))
	if err != nil {
		return nil, err
	}
	for key := range requestMsg.Headers {
		req.Header.Set(key, requestMsg.Headers[key])
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			// 忽略关闭错误
		}
	}(resp.Body)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}

// invokeAPI 统一的API调用方法
func (c *Client) invokeAPI(uri string, method string, request interface{}) ([]byte, error) {
	var jsonStr string
	if request != nil {
		jsonBytes, err := json.Marshal(request)
		if err != nil {
			return nil, err
		}
		jsonStr = string(jsonBytes)
	}

	config := AkskConfig{
		AccessKey:     c.config.AccessKey,
		SecretKey:     c.config.SecretKey,
		EndPoint:      c.config.EndPoint,
		Uri:           uri,
		Method:        method,
		SignedHeaders: c.config.SignedHeaders,
	}

	return Invoke(config, jsonStr)
}
