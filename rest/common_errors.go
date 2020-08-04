package rest

const (
	// BadRequest 通用错误码，客户端请求错误
	BadRequest = 400000000
	// InternalError 通用错误码，服务端内部错误
	InternalError = 500000000
)

var (
	commonErrorI18n = map[int]map[string]string{
		BadRequest: {
			Languages[0]: "请求错误",
			Languages[1]: "请求错误",
			Languages[2]: "Bad Request",
		},
		InternalError: {
			Languages[0]: "内部错误",
			Languages[1]: "內部錯誤",
			Languages[2]: "Internal Server Error",
		},
	}
)

func init() {
	Register(commonErrorI18n)
}
