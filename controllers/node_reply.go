package controllers

import (
	"encoding/json"
)

type NodeReplyController struct {
	BaseController
}

func (c *NodeReplyController) Run() {
	type Req struct {
		Text string `json:"text"`
	}
	var req Req
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	c.Data["json"] = map[string]interface{}{
		"code":    200,
		"message": req.Text,
	}
	c.ServeJSON()
}
