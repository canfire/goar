package main

import (
	"github.com/canfire/goar/apis/runtime/middleware"
	"github.com/canfire/goar/apis/runtime/server"
	"github.com/canfire/goar/app/words/admin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// registerAdminOnGroup 将管理端 API 注册到指定 RouterGroup.
//
// 这样管理端和 App 端共用同一个 gin.Engine, 同一个端口,
// 通过路由前缀 (/admin/v1/) 和权限中间件 (AuthMiddleWareEmployee) 隔离.
func registerAdminOnGroup(rg *gin.RouterGroup, db *gorm.DB, cfg admin.Config) {
	svc, err := admin.NewService(db, cfg)
	if err != nil {
		panic("init admin service: " + err.Error())
	}
	h := admin.NewHandler(svc)

	// 所有管理端接口需要员工权限
	rg.Use(middleware.AuthMiddleWare)
	rg.Use(middleware.AuthMiddleWareEmployee)

	rg.POST("Word.DictLookup", server.WrapHandler(h.DictLookup))
	rg.POST("Word.SearchImages", server.WrapHandler(h.SearchImages))
	rg.POST("Word.GenerateExamples", server.WrapHandler(h.GenerateExamples))
	rg.POST("Word.SynthesizeAudio", server.WrapHandler(h.SynthesizeAudio))
	rg.POST("Word.Create", server.WrapHandler(h.CreateWord))
	rg.POST("Word.Publish", server.WrapHandler(h.PublishWord))
	rg.POST("Word.List", server.WrapHandler(h.ListWords))
}
