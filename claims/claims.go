package claims

import (
	"fmt"

	"github.com/gin-gonic/gin"
	jwtinst "github.com/kyle-hy/component/instance/jwt"
	"github.com/kyle-hy/component/jwt"
)

// GetClaims 获取jwt的声明
func GetClaims(c *gin.Context) (*jwt.CustomClaims, error) {
	v, exists := c.Get("claims")
	if exists {
		if claims, ok := v.(*jwt.CustomClaims); ok {
			return claims, nil
		}
		return nil, fmt.Errorf("unknown data")

	}
	return ParseToken(c)
}

// GetUID 从Gin的Context中获取从jwt解析出来的用户ID
func GetUID(c *gin.Context) int64 {
	cl, err := GetClaims(c)
	if err != nil {
		return 0
	}
	return cl.UID
}

// GetUsername 从Gin的Context中获取从jwt解析出来的用户名
func GetUsername(c *gin.Context) string {
	cl, err := GetClaims(c)
	if err != nil {
		return ""
	}
	return cl.Username
}

// GetTid 从Gin的Context中获取从jwt解析出来的租户ID
func GetTid(c *gin.Context) int64 {
	cl, err := GetClaims(c)
	if err != nil {
		return 0
	}
	return cl.Tid
}

// IsTOwner 从Gin的Context中获取从jwt解析出来的租户所有者信息
func IsTOwner(c *gin.Context) bool {
	cl, err := GetClaims(c)
	if err != nil {
		return false
	}
	return cl.TOwner
}

// ParseToken 解析jwt的声明
func ParseToken(c *gin.Context) (*jwt.CustomClaims, error) {
	// jwt鉴权取头部X-Access-Token的token信息
	token := c.Request.Header.Get("X-Access-Token")
	claims, err := jwtinst.Inst().ParseToken(token)
	if err != nil {
		return nil, err
	}
	c.Set("claims", claims)
	return claims, nil
}
