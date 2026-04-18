package controllers

import (
	"github.com/beego/beego/v2/server/web"
)

// BaseController 所有控制器的父类
type BaseController struct {
	web.Controller
	UserId int64 // 当前登录用户ID
}

// Prepare 全局前置拦截（所有接口都会先走这里）
func (c *BaseController) Prepare() {
	path := c.Ctx.Request.URL.Path

	// 不需要登录就能访问的路径（白名单）
	allowPaths := map[string]bool{
		"/":                  true,
		"/index.html":        true, // 登录页
		"/main.html":         true, // 主框架页面 ✅ 必须加
		"/api/user/login":    true, // 登录接口
		"/api/user/register": true, // 注册接口
	}

	// 如果是放行路径，直接跳过校验
	if allowPaths[path] {
		return
	}

	// 从 Session 获取用户ID
	uid := c.GetSession("userId")
	if uid == nil {
		// 未登录
		if c.Ctx.Input.IsAjax() {
			// 接口请求：返回401
			c.Data["json"] = map[string]interface{}{
				"code": 401,
				"msg":  "请先登录",
			}
			c.ServeJSON()
			c.StopRun()
		} else {
			// 页面请求：跳转登录
			c.Redirect("/index.html", 302)
			c.StopRun()
		}
		return
	}

	// 赋值给当前控制器
	c.UserId = uid.(int64)
}
