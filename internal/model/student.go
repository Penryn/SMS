package model

import "time"

type Student struct {
	ID           int64     `gorm:"primaryKey;column:id" json:"id"`
	StudentID    string    `gorm:"size:12;unique;not null;column:student_id" json:"student_id"`
	Password     string    `gorm:"size:128;not null;column:password" json:"-"`
	Name         string    `gorm:"size:50;not null;column:name" json:"name"`
	Gender       string    `gorm:"size:1;column:gender" json:"gender,omitempty"`
	Age          int       `gorm:"column:age" json:"age"`
	CityID       int64     `gorm:"column:city_id" json:"city_id"`
	ClassID      int64     `gorm:"not null;column:class_id" json:"class_id"`
	GPA          float64   `gorm:"type:numeric(4,2);default:0;column:gpa" json:"gpa"`
	TotalCredits float64   `gorm:"type:numeric(5,2);default:0;column:total_credits" json:"total_credits"`
	CreateTime   time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime   time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
}
