package routers

import (
	"book_manage_system/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	v1Group := r.Group("/v1")
	{
		// 新增图书
		v1Group.POST("/", controller.CreateBookHandler)
		// 查询所有图书
		v1Group.GET("/", controller.GetAllBooksHandler)
		// 根据ID查询图书
		v1Group.GET("/:id", controller.GetBookByIDHandler)
		// 更新图书
		v1Group.PUT("/:id", controller.UpdateBookHandler)
		// 删除图书
		v1Group.DELETE("/:id", controller.DeleteBookHandler)
	}
	return r
}
