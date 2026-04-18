package node

type Node interface {
	Execute(config *NodeConfig, ctx *ExecContext) error
}

type FlowConfig struct {
	Nodes []NodeConfig `json:"nodes"`
	Edges []EdgeConfig `json:"edges"`
}

type NodeConfig struct {
	Id     string                 `json:"id"`
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config"`
}

type EdgeConfig struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type ExecContext struct {
	Input  map[string]interface{}
	Output map[string]interface{}
}

var nodeRegistry = map[string]Node{}

func RegisterNode(nodeType string, node Node) {
	nodeRegistry[nodeType] = node
}

func GetNodeRegistry() map[string]Node {
	return nodeRegistry
}
