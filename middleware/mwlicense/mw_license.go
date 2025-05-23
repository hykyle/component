package mwlicense

import (
	"strconv"

	"github.com/kyle-hy/common/utils"

	"github.com/gin-gonic/gin"
	"github.com/kyle-hy/component/claims"
	"github.com/kyle-hy/component/constant"
	"github.com/kyle-hy/component/resp"
)

var licenseExpired = "" // 失效时间

// License 授权许可校验中间件
func License() gin.HandlerFunc {
	return func(c *gin.Context) {
		un := claims.GetUsername(c) // 从token中获取用户名
		if un != "admin" && IsLicenseExpired() {
			resp.ResultCode(c, constant.CodeUnlicensed)
			c.Abort()
			return
		}

		c.Next()
	}
}

// CheckLicense 检查是否授权
func CheckLicense(username string) bool {
	if username != "admin" && IsLicenseExpired() {
		return false
	}

	return true
}

// UpdateLicenseExpired 更新授权许可过期时间
func UpdateLicenseExpired(le string) {
	// 加密
	if len(le) == 0 {
		return
	}
	licenseExpired = utils.Encrypt([]byte(le), "09de=-,&1i.")
}

// IsLicenseExpired 判断授权许可是否过期，未授权返回true
func IsLicenseExpired() bool {
	// 解密
	le, err := utils.Decrypt(licenseExpired, "09de=-,&1i.")
	if err != nil {
		return true
	}

	// 转时间戳
	ts, err := strconv.ParseInt(string(le), 10, 64)
	if err != nil {
		return true
	}

	// 判断过期时间
	if timestamp() > ts {
		return true
	}

	return false
}
