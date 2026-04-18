package models

import (
	"github.com/go-xorm/xorm"
	_ "github.com/mattn/go-sqlite3"
)

var Engine *xorm.Engine // 大写导出

func InitDB(dbFile string) error {
	var err error
	Engine, err = xorm.NewEngine("sqlite3", dbFile)
	if err != nil {
		return err
	}
	return Engine.Sync2(
		new(User),
		new(Flow),
		new(FlowExecLog),
	)
}
