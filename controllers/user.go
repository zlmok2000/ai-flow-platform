package controllers

import (
	"ai-flow-platform/models"
	"encoding/json"
)

type UserController struct {
	BaseController
}

type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// 登录接口 + 自动初始化管理员
func (c *UserController) Login() {
	// ======================
	// 自动初始化：如果用户表为空，创建 admin/123456
	// ======================
	count, err := models.Engine.Count(&models.User{})
	if err == nil && count == 0 {
		admin := models.User{
			Username: "admin",
			Password: "123456",
		}
		_, _ = models.Engine.Insert(&admin)
	}

	// 接收登录参数
	var req LoginReq
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	// 查询用户
	var user models.User
	has, _ := models.Engine.Where("username=? AND password=?", req.Username, req.Password).Get(&user)
	if !has {
		c.Data["json"] = map[string]interface{}{"code": 401, "msg": "账号或密码错误"}
		c.ServeJSON()
		return
	}

	// 写入session
	c.SetSession("userId", user.Id)

	c.Data["json"] = map[string]interface{}{
		"code": 200,
		"msg":  "登录成功",
		"data": map[string]interface{}{
			"id":       user.Id,
			"username": user.Username,
		},
	}
	c.ServeJSON()
}

// 用户注册
func (c *UserController) Register() {
	var req LoginReq
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)

	user := models.User{Username: req.Username, Password: req.Password}
	_, err := models.Engine.Insert(&user)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"code": 500, "msg": "注册失败"}
	} else {
		c.Data["json"] = map[string]interface{}{"code": 200, "msg": "注册成功"}
	}
	c.ServeJSON()
}
