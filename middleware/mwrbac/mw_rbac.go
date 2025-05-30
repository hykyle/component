package mwrbac

import (
	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/component/claims"
	"github.com/kyle-hy/component/constant"
	"github.com/kyle-hy/component/instance/casbininst"
	"github.com/kyle-hy/component/resp"
	"github.com/kyle-hy/zlog"
	"go.uber.org/zap"
)

// RBACAuth 鉴权拦截器
func RBACAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		sub := claims.GetUsername(c) // 从token中获取用户名
		tid := claims.GetTid(c)
		obj := c.Request.URL.Path // 获取请求的PATH
		act := c.Request.Method   // 获取请求方法

		fields := append([]zap.Field(nil), zap.String("sub", sub),
			zap.Int64("tentantID", tid), zap.String("obj", obj), zap.String("act", act))

		// 校验权限是否通过
		dom := casbininst.DomFunc(tid, claims.IsTOwner(c))
		ok, err := casbininst.Inst().Enforce(sub, dom, obj, act) // 域租户
		if err != nil {
			fields = append(fields, zap.Error(err))
		}
		if !ok {
			zlog.Warn(constant.CodeMsg(constant.CodePermDenied), fields...)
			resp.ResultCode(c, constant.CodePermDenied)
			c.Abort()
			return
		}
	}
}
