package mwcors

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/component/config/corscfg"
)

// CORS 解决跨域问题
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", corscfg.C.CORSCfg.AllowOrigin)
		c.Header("Access-Control-Allow-Headers", corscfg.C.CORSCfg.AllowHeaders)
		c.Header("Access-Control-Allow-Methods", corscfg.C.CORSCfg.AllowMethods)
		c.Header("Access-Control-Expose-Headers", corscfg.C.CORSCfg.ExposeHeaders)
		c.Header("Access-Control-Allow-Credentials", corscfg.C.CORSCfg.AllowCredentials)

		method := c.Request.Method
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		// 处理请求
		c.Next()
	}
}
