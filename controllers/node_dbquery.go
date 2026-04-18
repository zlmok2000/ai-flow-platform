package controllers

import (
	"encoding/json"
)

type NodeDbQueryController struct {
	BaseController
}

func (c *NodeDbQueryController) Run() {
	type Req struct {
		Sql string `json:"sql"`
	}
	var req Req
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	// 后续实现真实DB执行
	c.Data["json"] = map[string]interface{}{
		"code": 200,
		"data": []map[string]interface{}{
			{"id": 1, "name": "测试数据"},
		},
	}
	c.ServeJSON()
}
