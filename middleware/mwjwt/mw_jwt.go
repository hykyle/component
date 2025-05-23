package mwjwt

import (
	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/component/claims"
	"github.com/kyle-hy/component/constant"
	"github.com/kyle-hy/component/jwt"
	"github.com/kyle-hy/component/resp"
)

// JWTAuth .
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, err := claims.ParseToken(c)
		if err != nil {
			if err == jwt.ErrTokenExpired {
				resp.ResultCode(c, constant.CodeTokenExpired)
			} else {
				resp.ResultError(c, err)
			}
			c.Abort()
			return
		}

		c.Next()
	}
}
