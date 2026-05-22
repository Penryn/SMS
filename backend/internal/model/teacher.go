package model

import "time"

type Teacher struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`                              // 教师编号
	TeacherID  string    `gorm:"size:10;unique;not null;column:teacher_id" json:"teacher_id"` // 教师工号
	Password   string    `gorm:"size:128;not null;column:password" json:"password"`           // 教师密码
	Name       string    `gorm:"size:50;not null;column:name" json:"name"`                    // 姓名
	Gender     string    `gorm:"size:1;column:gender" json:"gender"`                          // 性别
	Age        int       `gorm:"column:age" json:"age"`                                       // 年龄
	Title      string    `gorm:"size:50;column:title" json:"title"`                           // 职称
	Phone      string    `gorm:"size:20;column:phone" json:"phone"`                           // 联系电话
	IsAdmin    bool      `gorm:"column:is_admin;default:false" json:"is_admin"`               // 是否为管理员
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`        // 创建时间
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`        // 更新时间
}
