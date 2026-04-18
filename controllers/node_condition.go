package controllers

import (
	"encoding/json"
	"strconv"
	"strings"
)

type NodeConditionController struct {
	BaseController
}

func (c *NodeConditionController) Run() {
	type Req struct {
		Left     string `json:"left"`
		Operator string `json:"operator"`
		Right    string `json:"right"`
	}

	var req Req
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	res := false
	left := strings.TrimSpace(req.Left)
	right := strings.TrimSpace(req.Right)

	switch req.Operator {
	case "==":
		res = left == right
	case "!=":
		res = left != right
	case ">":
		a, _ := strconv.ParseFloat(left, 64)
		b, _ := strconv.ParseFloat(right, 64)
		res = a > b
	case "<":
		a, _ := strconv.ParseFloat(left, 64)
		b, _ := strconv.ParseFloat(right, 64)
		res = a < b
	case "contains":
		res = strings.Contains(left, right)
	}

	c.Data["json"] = map[string]interface{}{
		"code":  200,
		"match": res,
	}
	c.ServeJSON()
}
