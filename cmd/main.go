package main

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// User 用户表
type User struct {
	gorm.Model
	Name      string `gorm:"size:32;not null"`
	Email     string `gorm:"unique;not null"`
	Password  string `gorm:"not null"`
	Posts     []Post `gorm:"foreignKey:UserID"`
	PostCount int    `gorm:"default:0"`
}

// Post 文章表
type Post struct {
	gorm.Model
	Title    string    `gorm:"size:128;not null"`
	Content  string    `gorm:"type:text;not null"`
	UserID   uint      `gorm:"not null"`
	User     User      `gorm:"foreignKey:UserID"`
	Comments []Comment `gorm:"foreignKey:PostID"`
}

func (p *Post) AfterCreate(tx *gorm.DB) error {
	// 更新对应用户的文章数量 +1
	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + 1")).Error
}

func createPost(db *gorm.DB) error {
	post := []Post{
		{
			Title:   "我的第一篇博客",
			Content: "这是使用GORM编写的博客内容～",
			UserID:  1, // 假设用户ID为1
		},
		{
			Title:   "我的第二篇博客",
			Content: "这是使用GORM编写的第二篇博客内容～",
			UserID:  1, // 假设用户ID为1
		},
	}

	db.Create(&post)
	var user User
	err := db.First(&user, post[0].UserID).Error
	if err != nil {
		return err
	}
	println("用户:", user.Name, "的文章数量:", user.PostCount)
	return nil
}

// Comment 评论表
type Comment struct {
	gorm.Model
	Content string `gorm:"type:text;not null"`
	PostID  uint   `gorm:"not null"`
	UserID  uint   `gorm:"not null"`
}

func main() {
	db := createTable()
	//addData(db)
	//selectPost(db)
	//selectMaxCommentPost(db)
	createPost(db)
}

// 🔥 修复：返回 *gorm.DB 指针（关键！）
func createTable() *gorm.DB {
	dbPath := "D:/Softstore/Sqlite/sqliteData/Blog.db"

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("数据库连接失败：" + err.Error())
	}

	// 🔥 修复：必须打开建表，否则没有表无法插入数据
	err = db.AutoMigrate(&User{}, &Post{}, &Comment{})
	if err != nil {
		panic("建表失败：" + err.Error())
	}

	println("✅ 博客数据库表创建成功！")
	return db
}

// 🔥 修复：参数使用 *gorm.DB
func addData(db *gorm.DB) {
	// 开启事务
	tx := db.Begin()

	// 延迟处理：崩溃自动回滚
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			println("❌ 程序异常，事务已回滚")
		}
	}()

	// ============= 1. 创建单个用户 =============
	user := User{
		Name:     "张三",
		Email:    "zhangsan@test",
		Password: "12345",
	}
	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		panic("创建用户失败: " + err.Error())
	}
	println("创建用户成功，用户ID：", user.ID)

	// ============= 2. 批量创建用户 =============
	users := []User{
		{Name: "李四", Email: "lisi@test", Password: "123456"},
		{Name: "王五", Email: "wangwu@test", Password: "123456"},
	}
	if err := tx.Create(&users).Error; err != nil {
		tx.Rollback()
		panic("批量创建用户失败: " + err.Error())
	}
	println("批量创建用户成功")

	// ============= 3. 创建文章 =============
	post := Post{
		Title:   "我的第一篇博客",
		Content: "这是使用GORM编写的博客内容～",
		UserID:  user.ID,
	}
	if err := tx.Create(&post).Error; err != nil {
		tx.Rollback()
		panic("发布文章失败: " + err.Error())
	}
	println("发布文章成功，文章ID：", post.ID)

	// ============= 4. 发表评论 =============
	comment := Comment{
		Content: "写得非常棒！",
		PostID:  post.ID,
		UserID:  user.ID,
	}
	if err := tx.Create(&comment).Error; err != nil {
		tx.Rollback()
		panic("发表评论失败: " + err.Error())
	}
	println("发表评论成功，评论ID：", comment.ID)

	// ============= 全部成功，提交事务 =============
	if err := tx.Commit().Error; err != nil {
		panic("事务提交失败: " + err.Error())
	}

	println("\n✅ 所有数据插入成功（事务已提交）！")
}

func selectPost(db *gorm.DB) {
	var user User
	err := db.Preload("Posts").Preload("Posts.Comments").First(&user, 1).Error
	if err != nil {
		panic("查询用户失败: " + err.Error())
	}

	println("用户:", user.Name)
	for _, post := range user.Posts {
		println("  文章:", post.Title)
		for _, comment := range post.Comments {
			println("    评论:", comment.Content)
		}
	}

}
func selectMaxCommentPost(db *gorm.DB) {
	var post Post
	sql := "SELECT * from posts JOIN (SELECT COUNT(*) ,post_id FROM comments GROUP BY post_id LIMIT 1) a WHERE a.post_id = posts.id"
	err := db.Raw(sql).Scan(&post).Error
	if err != nil {
		panic("查询评论最多的文章失败: " + err.Error())
	}
	println("评论最多的文章:", post.Title)
}
