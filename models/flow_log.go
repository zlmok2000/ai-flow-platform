package models

import "time"

type FlowExecLog struct {
	Id           int64     `xorm:"pk autoincr"`
	FlowId       int64     `xorm:"notnull"`
	UserId       int64     `xorm:"notnull"`
	InputParams  string    `xorm:"text"`
	OutputResult string    `xorm:"text"`
	Status       string    `xorm:"varchar(20)"`
	ErrorMsg     string    `xorm:"text"`
	ExecTime     time.Time `xorm:"created"`
}
