package node

func init() {
	RegisterNode("reply", &ReplyNode{})
}

type ReplyNode struct{}

func (n *ReplyNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	text, _ := config.Config["text"].(string)
	ctx.Output["reply"] = text
	return nil
}
