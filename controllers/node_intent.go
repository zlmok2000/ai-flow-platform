package controllers

import (
	"encoding/json"
	"strings"
)

type NodeIntentController struct {
	BaseController
}

func (c *NodeIntentController) Run() {
	type Req struct {
		Input      string `json:"input"`
		Prompt     string `json:"prompt"`
		IntentList string `json:"intent_list"`
	}

	var req Req
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]interface{}{"code": 400, "msg": "参数错误"}
		c.ServeJSON()
		return
	}

	intent := "其他"
	input := req.Input
	if strings.Contains(input, "你好") || strings.Contains(input, "在吗") {
		intent = "问候"
	} else if strings.Contains(input, "咨询") || strings.Contains(input, "怎么") || strings.Contains(input, "什么") {
		intent = "咨询"
	} else if strings.Contains(input, "投诉") || strings.Contains(input, "太差") {
		intent = "投诉"
	} else if strings.Contains(input, "预约") || strings.Contains(input, "挂号") {
		intent = "预约"
	}

	c.Data["json"] = map[string]interface{}{
		"code":   200,
		"intent": intent,
	}
	c.ServeJSON()
}
