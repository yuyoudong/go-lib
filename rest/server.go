package rest

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/unrolled/secure"

	"io/ioutil"
	"net/http"
	"time"

	jsoniter "github.com/json-iterator/go"
)

// ServerConfig 服务器配置
type ServerConfig struct {
	Host     string // 服务监听地址
	Port     int    // 服务监听端口
	SSLOn    bool   // SSL启用标志，true=启用，false=禁用
	CertFile string // SSL启用后，cert证书路径
	KeyFile  string // SSL启用后，key证书路径
}

// RunHTTPServer 运行HTTP服务器
func RunHTTPServer(svc ServerConfig, pof map[string]map[string]func(c *gin.Context)) error {
	r := gin.New()
	r.Use(gin.Recovery())
	r.UseRawPath = true
	for p, of := range pof {
		for o, f := range of {
			switch o {
			case "GET":
				r.GET(p, f)
			case "POST":
				r.POST(p, f)
			case "PUT":
				r.PUT(p, f)
			case "DELETE":
				r.DELETE(p, f)
			}
		}
	}
	hostPort := fmt.Sprintf("%s:%d", svc.Host, svc.Port)
	if svc.SSLOn {
		r.Use(func() gin.HandlerFunc {
			return func(c *gin.Context) {
				secreMiddleware := secure.New(secure.Options{
					SSLRedirect: true,
					SSLHost:     hostPort,
				})
				err := secreMiddleware.Process(c.Writer, c.Request)
				if err != nil {
					return
				}
				c.Next()
			}
		}())

		return r.RunTLS(hostPort, svc.CertFile, svc.KeyFile)
	}

	return r.Run(hostPort)
}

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
		body = e.Body
	default:
		statusCode = http.StatusInternalServerError
		body = NewHTTPError(e.Error(), InternalError, nil).Error()
	}

	c.Writer.Header().Set("Content-Type", "application/json")
	c.String(statusCode, body)
}
