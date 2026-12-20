package config

import (
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 全局数据库连接，service 层通过它读写 MySQL
var DB *gorm.DB

// 服务端口
const ServerPort = ":8080"

// Prometheus 地址，后面接 P95 查询时使用
const PrometheusURL = "http://127.0.0.1:9090"

// dsn 从环境变量 MYSQL_DSN 读取数据库连接串，避免把密码写进代码仓库
// 示例：root:你的密码@tcp(127.0.0.1:3306)/right_sizing_dashboard?charset=utf8mb4&parseTime=True&loc=Local
func dsn() string {
	if v := os.Getenv("MYSQL_DSN"); v != "" {
		return v
	}
	return "root:@tcp(127.0.0.1:3306)/right_sizing_dashboard?charset=utf8mb4&parseTime=True&loc=Local"
}

// InitDB 初始化 MySQL 连接
func InitDB() error {
	db, err := gorm.Open(mysql.Open(dsn()), &gorm.Config{})
	if err != nil {
		return err
	}

	DB = db
	return nil
}