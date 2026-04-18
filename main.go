package main

import (
	"ai-flow-platform/models"
	_ "ai-flow-platform/routers"
	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/server/web"
)

func main() {
	dbPath, _ := web.AppConfig.String("dbpath")
	err := models.InitDB(dbPath)
	if err != nil {
		logs.Error("数据库初始化失败:", err)
		return
	}
	logs.Info("数据库初始化成功")

	web.Run()
}
