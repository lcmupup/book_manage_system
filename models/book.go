package models

import (
	"book_manage_system/dao"

	"github.com/jinzhu/gorm"
)

type Book struct {
	gorm.Model
	Title  string  `gorm:"type:varchar(100);not null" json:"title"`  //标题
	Author string  `gorm:"type:varchar(50);not null" json:"author"`  //作者
	Price  float64 `gorm:"type:decimal(10,2);not null" json:"price"` //价格
	//Stock  int     `json:"stock"`  //库存量
}

// CreateBook 新增图书
func CreateBook(book *Book) (err error) {
	err = dao.DB.Create(&book).Error
	return
}

// GetAllBooks 查询所有图书
func GetAllBooks() (bookList []*Book, err error) {
	if err = dao.DB.Find(&bookList).Error; err != nil {
		return nil, err
	}
	return
}

// GetBookByID 根据ID查询单本图书
func GetBookByID(id string) (book *Book, err error) {
	book = new(Book)
	if err = dao.DB.Where("id = ?", id).First(book).Error; err != nil {
		return nil, err
	}
	return
}

// UpdateBook 更新图书信息
func UpdateBook(book *Book) (err error) {
	err = dao.DB.Save(&book).Error
	return
}

// DeleteBook 根据ID删除图书
func DeleteBook(id string) (err error) {
	err = dao.DB.Where("id = ?", id).Delete(&Book{}).Error
	//此处是软删除，如果想物理删除应使用dao.DB.Unscoped().Where("id = ?", id).Delete(&Book{})
	return
}
