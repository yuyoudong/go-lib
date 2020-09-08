package rest

import (
	"github.com/gin-gonic/gin"

	"io/ioutil"
	"net/http"
	"time"

	jsoniter "github.com/json-iterator/go"
)

// TimeStampToString 纳秒时间戳转RFC3339格式的字符串
func TimeStampToString(t int64) string {
	const num int64 = 1e9
	return time.Unix(t/num, 0).Format(time.RFC3339)
}

// StringToTimeStamp RFC3339格式的字符串转纳秒时间戳
func StringToTimeStamp(t string) (int64, error) {
	tt, err := time.Parse(time.RFC3339, t)
	if err != nil {
		return 0, err
	}
	return tt.UnixNano(), nil
}

// GetJSONValue 读取请求body
func GetJSONValue(c *gin.Context, v interface{}) error {
	body, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	err = jsoniter.Unmarshal(body, v)
	if err != nil {
		return NewHTTPError(err.Error(), BadRequest, nil)
	}
	return nil
}

// ReplyOK 响应成功
func ReplyOK(c *gin.Context, statusCode int, body interface{}) {
	b := make([]byte, 0)
	if body != nil {
		b, _ = jsoniter.Marshal(body)
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.String(statusCode, string(b))
}

// ReplyError 响应错误
func ReplyError(c *gin.Context, err error) {
	var statusCode int
	var body string
	switch e := err.(type) {
	case *HTTPError:
		statusCode = e.Code / 1e6
		body = e.Error()
	case ExHTTPError:
		statusCode = e.Status
		body = e.Error()
	default:
		statusCode = http.StatusInternalServerError
		body = NewHTTPError(e.Error(), InternalError, nil).Error()
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.String(statusCode, body)
}
