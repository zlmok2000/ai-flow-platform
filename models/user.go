package models

import "time"

type User struct {
	Id        int64     `xorm:"pk autoincr"`
	Username  string    `xorm:"varchar(50) unique notnull"`
	Password  string    `xorm:"varchar(100) notnull"`
	CreatedAt time.Time `xorm:"created"`
}
