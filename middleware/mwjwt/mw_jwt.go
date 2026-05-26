package mwjwt

import (
	"github.com/gin-gonic/gin"
	"github.com/hykyle/component/claims"
	"github.com/hykyle/component/constant"
	"github.com/hykyle/component/jwt"
	"github.com/hykyle/component/resp"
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
