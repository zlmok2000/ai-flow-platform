package node

func init() {
	RegisterNode("start", &StartNode{})
}

type StartNode struct{}

func (n *StartNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	ctx.Output["start"] = "流程启动成功"
	return nil
}
