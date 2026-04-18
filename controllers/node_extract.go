package controllers

import (
	"encoding/json"
)

type NodeExtractController struct {
	BaseController
}

func (c *NodeExtractController) Run() {
	type Req struct {
		Input  string `json:"input"`
		Prompt string `json:"prompt"`
	}
	var req Req
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	// 后续替换为真实大模型
	c.Data["json"] = map[string]interface{}{
		"code":   200,
		"result": "姓名：张三，年龄：30",
	}
	c.ServeJSON()
}
