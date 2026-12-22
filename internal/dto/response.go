package dto

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Code    string `json:"code"`    // "0" 成功, "1" 失败
	Message string `json:"message"` // 提示信息
	Data    any    `json:"data"`    // 业务数据
}

func Success(w http.ResponseWriter, data any) {
	resp := Response{
		Code:    "0",
		Message: "success",
		Data:    data,
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func Fail(w http.ResponseWriter, msg string) {
	resp := Response{
		Code:    "1",
		Message: msg,
		Data:    nil,
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// 注意：业务失败仍返回 200，靠 code 区分；也可根据约定返回 500
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
