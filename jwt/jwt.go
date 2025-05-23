package jwt

import (
	"errors"
	"time"

	"github.com/kyle-hy/common/utils"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/sync/singleflight"
)

var (
	single = &singleflight.Group{}
)

// Config .
type Config struct {
	Duration int64  `json:"duration"`
	Key      string `json:"key"`
}

// CustomClaims claims structure
type CustomClaims struct {
	BaseClaims
	BufferTime int64
	jwt.StandardClaims
}

// BaseClaims 附带的基本信息
type BaseClaims struct {
	UID      int64  `json:"uid,omitempty"` // 用户id
	Username string `json:"un,omitempty"`  // 用户名
	Tid      int64  `json:"tid,omitempty"` // 租户id
	TOwner   bool   `json:"ton,omitempty"` // 是否租户主
}

// 错误常量
var (
	ErrTokenExpired     = errors.New("token is expired")
	ErrTokenNotValidYet = errors.New("token not active yet")
	ErrTokenMalformed   = errors.New("that's not even a token")
	ErrTokenInvalid     = errors.New("couldn't handle this token")
)

// NewJWT .
func NewJWT(cfg *Config) *JWT {
	return &JWT{
		cfg: cfg,
	}
}

// JWT .
type JWT struct {
	cfg *Config
}

// CreateClaims .
func (j *JWT) CreateClaims(baseClaims BaseClaims) CustomClaims {
	// 对字符串内容加密
	baseClaims.Username = utils.Encrypt([]byte(baseClaims.Username), j.cfg.Key)

	claims := CustomClaims{
		BaseClaims: baseClaims,
		BufferTime: 3600 * 24, // 用法待定
		StandardClaims: jwt.StandardClaims{
			NotBefore: time.Now().Unix() - 1,              // 签名生效时间
			ExpiresAt: time.Now().Unix() + j.cfg.Duration, // 过期时间 配置文件
			Issuer:    "zss",                              // 签名的发行者
		},
	}
	return claims
}

// CreateToken 创建一个token
func (j *JWT) CreateToken(claims CustomClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.cfg.Key))
}

// UpdateToken 根据旧token生成新token, 使用归并回源避免并发问题
func (j *JWT) UpdateToken(oldToken string, claims CustomClaims) (string, error) {
	v, err, _ := single.Do("JWT:"+oldToken, func() (interface{}, error) {
		return j.CreateToken(claims)
	})
	return v.(string), err
}

// ParseToken 解析 token
func (j *JWT) ParseToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (i interface{}, e error) {
		return []byte(j.cfg.Key), nil
	})
	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok {
			if ve.Errors&jwt.ValidationErrorMalformed != 0 {
				return nil, ErrTokenMalformed
			} else if ve.Errors&jwt.ValidationErrorExpired != 0 {
				return nil, ErrTokenExpired
			} else if ve.Errors&jwt.ValidationErrorNotValidYet != 0 {
				return nil, ErrTokenNotValidYet
			} else {
				return nil, ErrTokenInvalid
			}
		}
	}
	if token != nil {
		if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
			undec, _ := utils.Decrypt(claims.Username, j.cfg.Key)
			claims.Username = string(undec)
			return claims, nil
		}
		return nil, ErrTokenInvalid
	}
	return nil, ErrTokenInvalid
}
