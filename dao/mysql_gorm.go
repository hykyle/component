package dao

import (
	"fmt"
	"time"

	"github.com/kyle-hy/component/logger/gormlog"
	"github.com/kyle-hy/zlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Model 硬删除的model
type Model struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ModelAuto 硬删除的model,id自增
type ModelAuto struct {
	ID        uint `gorm:"primarykey;autoIncrement"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ModelSoft 软删除模型
type ModelSoft struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// ModelAutoSoft 软删除模型,id自增
type ModelAutoSoft struct {
	ID        uint `gorm:"primarykey;autoIncrement"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// Config 数据库配置
type Config struct {
	Host string `json:"host"` //数据库地址
	Port int    `json:"port"` //数据库端口
	Name string `json:"name"` //数据库名称
	User string `json:"user"` //数据库用户
	Pswd string `json:"pswd"` //数据库密码
}

// NewMysqlHelper 构建mysql连接
func NewMysqlHelper(conf *Config) *gorm.DB {
	dataSource := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&collation=utf8mb4_general_ci",
		conf.User,
		conf.Pswd,
		conf.Host,
		conf.Port,
		conf.Name,
	)

	gormlog := gormlog.NewLogger(zlog.GetLogger())
	gormlog.SetAsDefault()
	db, err := gorm.Open(mysql.Open(dataSource), &gorm.Config{Logger: gormlog})
	if err != nil {
		panic(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(16)
	sqlDB.SetMaxOpenConns(128)

	return db
}
