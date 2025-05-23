package minio

import (
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Config minio配置项
type Config struct {
	Endpoint   string `json:"endpoint"`   // IP端口
	AccessKey  string `json:"accessKey"`  // 账号
	SecretKey  string `json:"secretKey"`  // 密码
	UseSSL     bool   `json:"useSSL"`     // SSL加密
	BucketName string `json:"bucketName"` // 默认桶
	Location   string `json:"location"`   // 时区
}

// NewMinio 标准api的client
func NewMinio(cfg *Config) *minio.Client {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		panic(err)
	}

	return client
}

// NewCore 低层级的内核api core
func NewCore(cfg *Config) *minio.Core {
	client, err := minio.NewCore(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		panic(err)
	}

	return client
}
