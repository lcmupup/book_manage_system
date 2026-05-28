package main

import (
	"book_manage_system/dao"
	"book_manage_system/models"
	"book_manage_system/routers"
)

func main() {
	//连接数据库
	if err := dao.InitMySQL(); err != nil {
		panic(err)
	}
	//程序关闭前断掉与数据库的连接
	defer dao.Close()

	// 把模型与数据库中的表对应起来
	dao.DB.AutoMigrate(&models.Book{})

	// 注册路由
	r := routers.SetupRouter()

	// 启动服务器
	r.Run()
}
