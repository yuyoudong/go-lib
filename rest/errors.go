package rest

import (
	"fmt"

	jsoniter "github.com/json-iterator/go"
)

var (
	// Languages 支持的语言
	Languages = [3]string{"zh_CN", "zh_TW", "en_US"}
)

var (
	i18n         = make(map[int]map[string]string)
	code2Message = make(map[int]string)
)

// SetLang 设置语言
func SetLang(lang string) {
	valid := false
	for _, l := range Languages {
		if l == lang {
			valid = true
		}
	}
	if !valid {
		panic("invalid lang")
	}
	for code := range i18n {
		code2Message[code] = i18n[code][lang]
	}
}

// Register 注册code对应message
func Register(langRes map[int]map[string]string) {
	for code, message := range langRes {
		if _, ok := i18n[code]; ok {
			panic(fmt.Sprintf("duplicate code: %v", code))
		}
		i18n[code] = make(map[string]string)
		for _, lang := range Languages {
			if m, ok := message[lang]; ok {
				i18n[code][lang] = m
			} else {
				panic(fmt.Sprintf("language %v not exists", lang))
			}
		}
	}
}

// HTTPError 服务错误结构体
type HTTPError struct {
	Cause       string                 `json:"cause"`
	Code        int                    `json:"code"`
	Message     string                 `json:"message"`
	Detail      map[string]interface{} `json:"detail,omitempty"`
	Description string                 `json:"description,omitempty"`
	Solution    string                 `json:"solution,omitempty"`
}

// SetErrAttribute 设置参数
type SetErrAttribute func(*HTTPError)

// SetDescription 设置description参数
// Deprecated: 如需设置 Description, 请使用 NewHTTPErrorV2
func SetDescription(description string) SetErrAttribute {
	return func(err *HTTPError) {
		err.Description = description
	}
}

// SetSolution 设置solution参数
func SetSolution(solution string) SetErrAttribute {
	return func(err *HTTPError) {
		err.Solution = solution
	}
}

// SetDetail 设置detail参数
func SetDetail(detail map[string]interface{}) SetErrAttribute {
	return func(e *HTTPError) {
		e.Detail = detail
	}
}

// NewHTTPErrorV2 新建一个HTTPError
func NewHTTPErrorV2(code int, description string, setters ...SetErrAttribute) *HTTPError {
	e := &HTTPError{
		Code:        code,
		Message:     code2Message[code],
		Cause:       description,
		Description: description,
	}

	// 设置可选属性
	for _, setter := range setters {
		setter(e)
	}

	return e
}

// NewHTTPError 新建一个HTTPError
func NewHTTPError(cause string, code int, detail map[string]interface{}, params ...SetErrAttribute) *HTTPError {
	httpError := &HTTPError{
		Cause:   cause,
		Code:    code,
		Message: code2Message[code],
		Detail:  detail,
	}
	for _, p := range params {
		p(httpError)
	}

	return httpError
}

func (err HTTPError) Error() string {
	errstr, _ := jsoniter.Marshal(err)
	return string(errstr)
}

// ExHTTPError 其他服务响应的错误结构体
type ExHTTPError struct {
	Status int
	Body   []byte
}

func (err ExHTTPError) Error() string {
	return string(err.Body)
}
