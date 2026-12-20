package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"right-sizing-backend/config"
	"right-sizing-backend/internal/controller"
)

func main() {
	// 1. 初始化 MySQL
	if err := config.InitDB(); err != nil {
		log.Fatal("数据库连接失败：", err)
	}
	log.Println("mysql 连接成功")

	// 2. 初始化 gin，Default 自带日志和 panic 恢复中间件
	r := gin.Default()

	// 3. 注册路由
	recordCtrl := controller.NewRecordController()
	recommendCtrl := controller.NewRecommendController()

	api := r.Group("/api")
	{
		api.GET("/records", recordCtrl.List)
		api.GET("/recommendation", recommendCtrl.Recommend)
	}

	// 4. 启动服务
	log.Println("服务启动，监听 " + config.ServerPort)
	if err := r.Run(config.ServerPort); err != nil {
		log.Fatal("服务启动失败：", err)
	}
}
