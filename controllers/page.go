package controllers

type PageController struct {
	BaseController
}

func (c *PageController) Index() {
	c.Redirect("/index.html", 302)
}

func (c *PageController) LoginPage() {
	c.TplName = "index.html"
}

func (c *PageController) MainPage() {
	c.TplName = "main.html"
}

func (c *PageController) FlowList() {
	c.TplName = "flow_list.html"
}

func (c *PageController) Editor() {
	c.TplName = "editor.html"
}

func (c *PageController) RunFlow() {
	c.TplName = "run.html"
}
