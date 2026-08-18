package biz

// 定义错误结构体
type ErrorUtil struct {
	Code int
	Msg  string
}

func NewError(code int, msg string) *ErrorUtil {
	return &ErrorUtil{
		Code: code,
		Msg:  msg,
	}
}
