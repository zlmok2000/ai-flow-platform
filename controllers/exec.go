package controllers

import (
	"ai-flow-platform/models"
	"encoding/json"
	"strings"
)

// ExecController 流程执行总调度
type ExecController struct {
	BaseController
}

// RunFlow 执行整个流程
func (c *ExecController) RunFlow() {
	type Req struct {
		FlowId    int64  `json:"flow_id"`
		UserInput string `json:"user_input"`
	}

	var req Req
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	// 1. 获取流程配置
	var flow models.Flow
	models.Engine.ID(req.FlowId).Get(&flow)

	var flowConfig struct {
		Nodes []map[string]interface{} `json:"nodes"`
		Edges []map[string]interface{} `json:"edges"`
	}
	json.Unmarshal([]byte(flow.ConfigJson), &flowConfig)

	// 2. 默认从开始节点执行
	result := map[string]interface{}{
		"code":    200,
		"message": "流程执行成功",
		"intent":  "",
	}

	// 3. 调度执行AI意图分类节点（示例）
	for _, node := range flowConfig.Nodes {
		t := node["type"].(string)
		cfg := node["config"].(map[string]interface{})

		if t == "intent_classify" {
			intent := runIntentNode(cfg, req.UserInput)
			result["intent"] = intent
		}

		if t == "reply" {
			result["reply"] = cfg["text"]
		}
	}

	c.Data["json"] = result
	c.ServeJSON()
}

// 调度到意图节点执行
func runIntentNode(config map[string]interface{}, input string) string {
	intentList, _ := config["intent_list"].(string)
	prompt, _ := config["prompt"].(string)

	// 调用独立controller逻辑
	nc := NodeIntentController{}
	return nc.mockClassify(input, intentList, prompt)
}

// 给exec调用的内部方法
func (nc *NodeIntentController) mockClassify(input, intentList, prompt string) string {
	intent := "其他"
	if strings.Contains(input, "你好") || strings.Contains(input, "在吗") {
		intent = "问候"
	} else if strings.Contains(input, "咨询") || strings.Contains(input, "怎么") {
		intent = "咨询"
	} else if strings.Contains(input, "投诉") {
		intent = "投诉"
	} else if strings.Contains(input, "预约") {
		intent = "预约"
	}
	return intent
}
