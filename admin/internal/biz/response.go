package biz

import (
	"encoding/json"
	"net/http"

	"gozero-info/admin/internal/types"
)

// 成功的函数
func Success(data interface{}, message ...string) *types.CommonResponse {
	if len(message) > 0 {
		return &types.CommonResponse{
			Code:    OK,
			Message: message[0],
			Data:    data,
			Success: true,
		}
	}
	return &types.CommonResponse{
		Code:    OK,
		Data:    data,
		Success: true,
	}
}

// 失败的函数
func Error(err *ErrorUtil) *types.CommonResponse {
	return &types.CommonResponse{
		Code:    err.Code,
		Message: err.Msg,
		Success: false,
	}
}

// WriteErrorResponse 直接向客户端写入 JSON 错误响应（供中间件使用）
func WriteErrorResponse(w http.ResponseWriter, err *ErrorUtil, status int) {
	data, _ := json.Marshal(Error(err))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
