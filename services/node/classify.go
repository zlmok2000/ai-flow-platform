package node

import "ai-flow-platform/utils" // 改为 utils，无循环

func init() {
	RegisterNode("classify", &ClassifyNode{})
}

type ClassifyNode struct{}

func (n *ClassifyNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	input := ctx.Input["question"].(string)
	result, _ := utils.AIChat("对问题分类：" + input)
	ctx.Output["classify"] = result
	return nil
}
