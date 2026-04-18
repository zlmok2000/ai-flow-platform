package node

import "strings"

func init() {
	RegisterNode("condition", &ConditionNode{})
}

type ConditionNode struct{}

func (n *ConditionNode) Execute(config *NodeConfig, ctx *ExecContext) error {
	// 从节点配置拿条件
	left, _ := config.Config["left"].(string)
	op, _ := config.Config["operator"].(string)
	right, _ := config.Config["right"].(string)

	// 从上下文取值（支持 ${xxx} 变量）
	leftVal := getCtxValue(left, ctx)
	rightVal := getCtxValue(right, ctx)

	// 简单比较
	result := false
	switch op {
	case "==":
		result = leftVal == rightVal
	case "!=":
		result = leftVal != rightVal
	case "contains":
		result = contains(leftVal, rightVal)
	}

	ctx.Output["condition_result"] = result
	ctx.Output["next_node"] = map[bool]string{
		true:  config.Config["next_true"].(string),
		false: config.Config["next_false"].(string),
	}
	return nil
}

// 从 ctx 取 ${key} 变量
func getCtxValue(s string, ctx *ExecContext) string {
	if len(s) > 3 && s[:2] == "${" && s[len(s)-1] == '}' {
		key := s[2 : len(s)-1]
		if v, ok := ctx.Output[key].(string); ok {
			return v
		}
		if v, ok := ctx.Input[key].(string); ok {
			return v
		}
	}
	return s
}

func contains(a, b string) bool {
	return len(a) > 0 && len(b) > 0 && strings.Contains(a, b)
}
