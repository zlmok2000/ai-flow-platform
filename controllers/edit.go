package controllers

type EditController struct {
	BaseController // 继承你的权限基类，自动校验登录
}

// 开始节点配置页
func (c *EditController) Start() {
	c.TplName = "edit_start.html"
}

// AI意图分类
func (c *EditController) Intent() {
	c.TplName = "edit_intent.html"
}

// 回复节点
func (c *EditController) Reply() {
	c.TplName = "edit_reply.html"
}

// 变量提取节点
func (c *EditController) Extract() {
	c.TplName = "edit_extract.html"
}

// 数据库查询节点
func (c *EditController) Db() {
	c.TplName = "edit_db.html"
}
