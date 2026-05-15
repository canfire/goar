package admin

import (
	"github.com/canfire/goar/apis/runtime/server"
	"gorm.io/gorm"
)

// RegisterRoutes 注册管理端 API 路由.
//
// 所有路由挂在 adminRouter 下, 需要员工权限.
//
// 使用方式:
//
//	adminRouter := server.NewRouter("/admin/v1/")
//	admin.RegisterRoutes(adminRouter, db, cfg)
//
// 注册的路由:
//
//	POST /admin/v1/Word.DictLookup       查询字典
//	POST /admin/v1/Word.SearchImages     搜索图片
//	POST /admin/v1/Word.GenerateExamples LLM 生成例句
//	POST /admin/v1/Word.SynthesizeAudio  TTS 合成音频
//	POST /admin/v1/Word.Create           创建词条
//	POST /admin/v1/Word.Publish          发布词条
//	POST /admin/v1/Word.List             列表查询
func RegisterRoutes(router *server.Router, db *gorm.DB, cfg Config) error {
	svc, err := NewService(db, cfg)
	if err != nil {
		return err
	}
	h := NewHandler(svc)

	router.PRequireEmployee("Word.DictLookup", h.DictLookup)
	router.PRequireEmployee("Word.SearchImages", h.SearchImages)
	router.PRequireEmployee("Word.GenerateExamples", h.GenerateExamples)
	router.PRequireEmployee("Word.SynthesizeAudio", h.SynthesizeAudio)
	router.PRequireEmployee("Word.Create", h.CreateWord)
	router.PRequireEmployee("Word.Publish", h.PublishWord)
	router.PRequireEmployee("Word.List", h.ListWords)
	return nil
}
