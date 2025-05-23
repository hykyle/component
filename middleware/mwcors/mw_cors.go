package mwcors

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/component/config/cors"
)

// CORS 解决跨域问题
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", cors.C.CORSCfg.AllowOrigin)
		c.Header("Access-Control-Allow-Headers", cors.C.CORSCfg.AllowHeaders)
		c.Header("Access-Control-Allow-Methods", cors.C.CORSCfg.AllowMethods)
		c.Header("Access-Control-Expose-Headers", cors.C.CORSCfg.ExposeHeaders)
		c.Header("Access-Control-Allow-Credentials", cors.C.CORSCfg.AllowCredentials)

		method := c.Request.Method
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		// 处理请求
		c.Next()
	}
}
