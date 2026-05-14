package words

import (
	"github.com/canfire/goar/apis/runtime/server"
	"gorm.io/gorm"
)

// RegisterRoutes 注册单词模块的所有 API 路由.
//
// 使用方式:
//
//	router := server.NewRouter("/v1/")
//	words.RegisterRoutes(router, db)
//
// 注册的路由:
//
//	POST /v1/Word.LearnableBatch   获取可学新词 (需登录)
//	POST /v1/Word.Detail           获取单词详情
//	POST /v1/Word.Question         生成选择题
//	POST /v1/Word.SubmitReview     提交复习结果 (需登录)
//	POST /v1/Word.DueReview        获取待复习词 (需登录)
//	POST /v1/Word.Stats            学习统计 (需登录)
func RegisterRoutes(router *server.Router, db *gorm.DB) {
	svc := NewService(db)
	h := NewHandler(svc)

	router.PRequireLogin("Word.LearnableBatch", h.LearnableBatch)
	router.Post("Word.Detail", h.WordDetail)
	router.Post("Word.Question", h.GenerateQuestion)
	router.PRequireLogin("Word.SubmitReview", h.SubmitReview)
	router.PRequireLogin("Word.DueReview", h.DueReview)
	router.PRequireLogin("Word.Stats", h.Stats)
}
