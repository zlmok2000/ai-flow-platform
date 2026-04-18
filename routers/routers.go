package routers

import (
	"ai-flow-platform/controllers"
	"github.com/beego/beego/v2/server/web"
)

func init() {
	web.BConfig.WebConfig.Session.SessionOn = true

	web.SetStaticPath("/js", "static/js")
	web.SetStaticPath("/css", "static/css")
	web.SetStaticPath("/images", "static/images")

	// 页面路由
	web.Router("/", &controllers.PageController{}, "GET:Index")
	web.Router("/index.html", &controllers.PageController{}, "GET:LoginPage")
	web.Router("/main.html", &controllers.PageController{}, "GET:MainPage")
	web.Router("/flow_list.html", &controllers.PageController{}, "GET:FlowList")
	web.Router("/editor.html", &controllers.PageController{}, "GET:Editor")
	web.Router("/run.html", &controllers.PageController{}, "GET:RunFlow")

	// 新加：节点配置页面，全部走 BaseController 权限
	web.Router("/edit/start", &controllers.EditController{}, "get:Start")
	web.Router("/edit/intent", &controllers.EditController{}, "get:Intent")
	web.Router("/edit/reply", &controllers.EditController{}, "get:Reply")
	web.Router("/edit/extract", &controllers.EditController{}, "get:Extract")
	web.Router("/edit/db", &controllers.EditController{}, "get:Db")

	// 新增意图分类测试接口路由
	web.Router("/api/intent/test", &controllers.NodeIntentController{}, "post:Test")

	// 用户
	web.Router("/api/user/login", &controllers.UserController{}, "POST:Login")
	web.Router("/api/user/register", &controllers.UserController{}, "POST:Register")

	// 流程
	web.Router("/api/flow/save", &controllers.FlowController{}, "POST:Save")
	web.Router("/api/flow/list", &controllers.FlowController{}, "GET:List")
	web.Router("/api/flow/delete", &controllers.FlowController{}, "POST:Delete")
	web.Router("/api/flow/run", &controllers.ExecController{}, "POST:RunFlow")

	// 节点
	web.Router("/api/node/intent/run", &controllers.NodeIntentController{}, "POST:Run")
	web.Router("/api/node/condition/run", &controllers.NodeConditionController{}, "POST:Run")
	web.Router("/api/node/reply/run", &controllers.NodeReplyController{}, "POST:Run")
	web.Router("/api/node/extract/run", &controllers.NodeExtractController{}, "POST:Run")
	web.Router("/api/node/dbquery/run", &controllers.NodeDbQueryController{}, "POST:Run")
}
