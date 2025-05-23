package minio

import (
	"sync"

	minioCfg "github.com/kyle-hy/component/config/minio"
	minioComp "github.com/kyle-hy/component/minio"
	"github.com/minio/minio-go/v7"
)

// 模块唯一全局变量
var minioClient *minio.Client
var clientOnce sync.Once

var minioCore *minio.Core
var coreOnce sync.Once

// InstClient minio连接
func InstClient() *minio.Client {
	clientOnce.Do(func() {
		minioClient = minioComp.NewMinio(&minioCfg.C.MinioCfg)
	})
	return minioClient
}

// InstCore minio的core
func InstCore() *minio.Core {
	coreOnce.Do(func() {
		minioCore = minioComp.NewCore(&minioCfg.C.MinioCfg)
	})
	return minioCore
}
