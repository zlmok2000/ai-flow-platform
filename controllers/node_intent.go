package controllers

import (
	"ai-flow-platform/services/node"
	"encoding/json"
	"strings"
)

type NodeIntentController struct {
	BaseController
}

// Run 原有硬编码分类逻辑（保留，兼容旧逻辑）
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

// Test 新增：调用大模型的意图分类测试接口（供前端edit_intent.html调用）
// Test 新增：调用大模型的意图分类测试接口
func (c *NodeIntentController) Test() {
	// 定义前端请求参数结构
	type TestIntentReq struct {
		Model     string `json:"model"`      // 模型名称（传给utils.AIChat使用）
		Intents   string `json:"intents"`    // 可选意图（换行分隔）
		Prompt    string `json:"prompt"`     // 系统提示词
		TestInput string `json:"test_input"` // 用户测试输入文本
	}

	var req TestIntentReq
	// 解析前端JSON请求
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]interface{}{
			"code": 400,
			"msg":  "参数解析失败：" + err.Error(),
		}
		c.ServeJSON()
		return
	}

	// 参数校验
	if strings.TrimSpace(req.Model) == "" {
		c.Data["json"] = map[string]interface{}{
			"code": 400,
			"msg":  "模型名称不能为空",
		}
		c.ServeJSON()
		return
	}
	if strings.TrimSpace(req.TestInput) == "" {
		c.Data["json"] = map[string]interface{}{
			"code": 400,
			"msg":  "测试输入文本不能为空",
		}
		c.ServeJSON()
		return
	}

	// 调用service层的意图分类方法（传入模型参数）
	intent, err := node.IntentClassify(req.TestInput, req.Prompt, req.Intents, req.Model)
	if err != nil {
		c.Data["json"] = map[string]interface{}{
			"code": 500,
			"msg":  "意图分类失败：" + err.Error(),
		}
		c.ServeJSON()
		return
	}

	// 返回成功结果
	c.Data["json"] = map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": map[string]string{
			"intent": intent,
		},
	}
	c.ServeJSON()
}
