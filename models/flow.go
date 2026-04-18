package models

import "time"

type Flow struct {
	Id          int64     `xorm:"pk autoincr"`
	Name        string    `xorm:"varchar(100) notnull"`
	Description string    `xorm:"text"`
	UserId      int64     `xorm:"notnull"`
	ConfigJson  string    `xorm:"text notnull"`
	CreatedAt   time.Time `xorm:"created"`
	UpdatedAt   time.Time `xorm:"updated"`
}
