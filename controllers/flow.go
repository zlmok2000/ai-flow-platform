package controllers

import (
	"ai-flow-platform/models"
	"encoding/json"
	"github.com/beego/beego/v2/core/logs"
)

type FlowController struct {
	BaseController
}

type SaveFlowReq struct {
	Id         int64  `json:"id"`
	Name       string `json:"name"`
	UserId     int64  `json:"user_id"`
	ConfigJson string `json:"config_json"`
}

func (c *FlowController) Save() {
	body := c.Ctx.Input.RequestBody
	var req SaveFlowReq
	err := json.Unmarshal(body, &req)
	if err != nil {
		logs.Error("flow save error=" + err.Error())
		c.Data["json"] = map[string]interface{}{"code": 400, "msg": "参数错误"}
		c.ServeJSON()
		return
	}

	flow := models.Flow{
		Name:       req.Name,
		UserId:     req.UserId,
		ConfigJson: req.ConfigJson,
	}

	if req.Id > 0 {
		flow.Id = req.Id
		_, err = models.Engine.ID(flow.Id).Update(&flow)
	} else {
		_, err = models.Engine.Insert(&flow)
	}

	if err != nil {
		c.Data["json"] = map[string]interface{}{"code": 500, "msg": "保存失败"}
	} else {
		c.Data["json"] = map[string]interface{}{"code": 200, "msg": "保存成功"}
	}
	c.ServeJSON()
}

func (c *FlowController) List() {
	userId, _ := c.GetInt64("user_id")
	var list []models.Flow
	models.Engine.Where("user_id=?", userId).Find(&list)
	c.Data["json"] = map[string]interface{}{
		"code": 200,
		"data": list,
	}
	c.ServeJSON()
}

func (c *FlowController) Delete() {
	type Req struct {
		Id int64 `json:"id"`
	}
	var req Req
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)
	models.Engine.ID(req.Id).Delete(&models.Flow{})
	c.Data["json"] = map[string]interface{}{"code": 200, "msg": "删除成功"}
	c.ServeJSON()
}
