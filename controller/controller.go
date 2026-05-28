package controller

import (
	"book_manage_system/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateBookHandler 处理「新增图书」请求
func CreateBookHandler(c *gin.Context) {
	// 1.从请求中把数据拿出来
	var book models.Book
	c.BindJSON(&book)

	// 2.存入数据库
	err := models.CreateBook(&book)

	// 3.返回响应
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, book)
	}
}

// GetAllBooksHandler 处理「查询所有图书」请求
func GetAllBooksHandler(c *gin.Context) {
	bookList, err := models.GetAllBooks()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, bookList)
	}
}

// GetBookByIDHandler 处理「根据ID查询图书」请求
func GetBookByIDHandler(c *gin.Context) {
	id := c.Param("id")
	book, err := models.GetBookByID(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, book)
	}
}

// UpdateBookHandler 处理「更新图书」请求
func UpdateBookHandler(c *gin.Context) {
	//先根据id找到要更新的图书
	id := c.Param("id")
	book, err := models.GetBookByID(id)
	//如果这个图书不存在则无法更新，返回error信息
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	c.BindJSON(&book) //将前端传来的JSON数据绑定到book，这一步没有改变book的id字段，所以后续的Save会执行更新操作
	//执行更新操作
	if err = models.UpdateBook(book); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, book)
	}
}

// DeleteBookHandler 处理「删除图书」请求
func DeleteBookHandler(c *gin.Context) {
	id := c.Param("id")
	if err := models.DeleteBook(id); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusOK, gin.H{id: "deleted"})
	}
}
