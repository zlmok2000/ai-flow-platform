package node

import (
	"ai-flow-platform/models"
	"fmt"
)

func init() {
	RegisterNode("db_query", &DBQueryNode{})
}

type DBQueryNode struct{}

func (n *DBQueryNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	sql, _ := config.Config["sql"].(string)
	var list []map[string]string
	err := models.Engine.SQL(sql).Find(&list)
	if err != nil {
		return err
	}
	ctx.Output["db_result"] = list
	fmt.Println("DB结果:", list)
	return nil
}
