package node

import "ai-flow-platform/utils" // 改为 utils，无循环

func init() {
	RegisterNode("extract", &ExtractNode{})
}

type ExtractNode struct{}

func (n *ExtractNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	input := ctx.Input["text"].(string)
	result, _ := utils.AIChat("提取关键词：" + input)
	ctx.Output["extract"] = result
	return nil
}
