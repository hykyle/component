// Package resp api 返回的统一格式
package resp

import (
	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/component/constant"
)

// Result api返回数据的统一格式
type Result struct {
	Success bool        `json:"success" example:"true"` // 成功标识
	Code    int         `json:"code" example:"200"`     // 错误码
	Message string      `json:"msg" example:"ok"`       // 错误信息
	Data    interface{} `json:"data"`                   // 数据内容
}

// ResultOK 成功返回
func ResultOK(ctx *gin.Context) {
	obj := Result{
		Success: true,
		Code:    CodeHTTPOK,
		Message: constant.CodeMsg(CodeHTTPOK),
		Data:    struct{}{},
	}
	ctx.JSON(200, obj)
}

// ResultOKWithMsg 错误码和标识都为成功，但msg不是"ok"
func ResultOKWithMsg(ctx *gin.Context, msg string) {
	obj := Result{
		Success: true,
		Code:    CodeHTTPOK,
		Message: msg,
		Data:    struct{}{},
	}
	ctx.JSON(200, obj)
}

// ResultData 成功返回数据
func ResultData(ctx *gin.Context, data interface{}) {
	obj := Result{
		Success: true,
		Code:    CodeHTTPOK,
		Message: constant.CodeMsg(CodeHTTPOK),
		Data:    struct{}{},
	}
	if data != nil {
		obj.Data = data
	}
	ctx.JSON(200, obj)
}

// ResultDataWithMsg 成功返回数据，附带错误信息
func ResultDataWithMsg(ctx *gin.Context, msg string, data interface{}) {
	obj := Result{
		Success: true,
		Code:    CodeHTTPOK,
		Message: msg,
		Data:    struct{}{},
	}
	if data != nil {
		obj.Data = data
	}
	ctx.JSON(200, obj)
}

// ResultList 成功返回数据列表(key和value的数据对列表)
func ResultList(ctx *gin.Context, list ...interface{}) {
	ResultListWithMsg(ctx, constant.CodeMsg(CodeHTTPOK), list...)
}

// ResultListWithMsg 成功返回数据列表(key和value的数据对列表)
func ResultListWithMsg(ctx *gin.Context, msg string, list ...interface{}) {
	obj := Result{
		Success: true,
		Code:    CodeHTTPOK,
		Message: msg,
		Data:    struct{}{},
	}

	if len(list) > 0 {
		data := gin.H{}
		for i := 0; i < len(list); i += 2 {
			if key, ok := list[i].(string); ok {
				data[key] = list[i+1]
			}
		}
		obj.Data = data
	}
	ctx.JSON(200, obj)
}

// ResultCode 返回错误码信息
func ResultCode(ctx *gin.Context, code int) {
	succ := false
	if code == CodeHTTPOK {
		succ = true
	}
	ctx.JSON(200, Result{
		Success: succ,
		Code:    code,
		Message: constant.CodeMsg(code),
		Data:    struct{}{},
	})
}

// ResultError 返回错误信息
func ResultError(ctx *gin.Context, err error) {
	ctx.JSON(200,
		Result{
			Success: false,
			Code:    CodeHTTPError,
			Message: err.Error(),
			Data:    struct{}{},
		})
}

// 错误码
const (
	CodeHTTPOK    = 200 // http 成功码
	CodeHTTPError = 500 // http 错误码
)

func init() {
	constant.RegisterCode(CodeHTTPOK, "ok")
	constant.RegisterCode(CodeHTTPError, "error")
}
