package services

import (
	"ai-flow-platform/models"
	"ai-flow-platform/services/node"
	"encoding/json"
	"fmt"
)

type FlowEngine struct{}

func NewFlowEngine() *FlowEngine {
	return &FlowEngine{}
}

func (e *FlowEngine) Run(flowId, userId int64, input map[string]interface{}) (map[string]interface{}, error) {
	var flow models.Flow
	has, err := models.Engine.ID(flowId).Get(&flow)
	if !has || err != nil {
		return nil, fmt.Errorf("流程不存在")
	}

	var flowConfig node.FlowConfig
	if err := json.Unmarshal([]byte(flow.ConfigJson), &flowConfig); err != nil {
		return nil, err
	}

	ctx := &node.ExecContext{
		Input:  input,
		Output: make(map[string]interface{}),
	}

	nodeMap := node.GetNodeRegistry()
	nodeMapByID := make(map[string]*node.NodeConfig)
	for i := range flowConfig.Nodes {
		nodeMapByID[flowConfig.Nodes[i].Id] = &flowConfig.Nodes[i]
	}

	// 从 start 节点开始执行
	currentID := findStartNode(flowConfig.Nodes)
	if currentID == "" {
		return nil, fmt.Errorf("未找到开始节点")
	}

	visited := make(map[string]bool)
	maxStep := 100 // 防死循环

	for step := 0; step < maxStep; step++ {
		if currentID == "" || visited[currentID] {
			break
		}
		visited[currentID] = true

		n, ok := nodeMapByID[currentID]
		if !ok {
			break
		}

		handler, ok := nodeMap[n.Type]
		if !ok {
			return nil, fmt.Errorf("未知节点类型: %s", n.Type)
		}
		if err := handler.Execute(n, ctx); err != nil {
			e.saveLog(flowId, userId, input, ctx.Output, "failed", err.Error())
			return nil, err
		}

		// 条件节点自动选择下一个节点
		if n.Type == "condition" {
			res, _ := ctx.Output["condition_result"].(bool)
			next, _ := ctx.Output["next_node"].(map[bool]string)
			currentID = next[res]
			continue
		}

		// 普通节点按连线找下一个
		currentID = findNextNode(currentID, flowConfig.Edges)
	}

	e.saveLog(flowId, userId, input, ctx.Output, "success", "")
	return ctx.Output, nil
}

func findStartNode(nodes []node.NodeConfig) string {
	for _, n := range nodes {
		if n.Type == "start" {
			return n.Id
		}
	}
	return ""
}

func findNextNode(from string, edges []node.EdgeConfig) string {
	for _, e := range edges {
		if e.From == from {
			return e.To
		}
	}
	return ""
}

func (e *FlowEngine) saveLog(flowId, userId int64, input, output map[string]interface{}, status, errMsg string) {
	inputStr, _ := json.Marshal(input)
	outputStr, _ := json.Marshal(output)
	log := models.FlowExecLog{
		FlowId:       flowId,
		UserId:       userId,
		InputParams:  string(inputStr),
		OutputResult: string(outputStr),
		Status:       status,
		ErrorMsg:     errMsg,
	}
	models.Engine.Insert(&log)
}
