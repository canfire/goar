package words

import (
	"time"

	"github.com/canfire/goar/apis/apiobj"
	grt "github.com/canfire/goar/apis/runtime"
	"github.com/gin-gonic/gin"
)

// Handler HTTP 接口层, 将 Service 暴露为 API.
type Handler struct {
	svc *Service
}

// NewHandler 构造 Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ---------- API 请求/响应结构 ----------

// LearnableBatchAPIReq 获取可学新词 API 请求.
type LearnableBatchAPIReq struct {
	apiobj.BaseRequest
	Request struct {
		Limit int `json:"limit"`
	}
}

// LearnableBatchAPIResp 获取可学新词 API 响应.
type LearnableBatchAPIResp struct {
	apiobj.BaseResponse
	Data *LearnableBatchResp `json:"data"`
}

// WordDetailAPIReq 单词详情 API 请求.
type WordDetailAPIReq struct {
	apiobj.BaseRequest
	Request struct {
		WordID uint `json:"word_id"`
	}
}

// WordDetailAPIResp 单词详情 API 响应.
type WordDetailAPIResp struct {
	apiobj.BaseResponse
	Data *WordWithMaterial `json:"data"`
}

// GenerateQuestionAPIReq 出题 API 请求.
type GenerateQuestionAPIReq struct {
	apiobj.BaseRequest
	Request struct {
		WordID uint `json:"word_id"`
	}
}

// GenerateQuestionAPIResp 出题 API 响应.
type GenerateQuestionAPIResp struct {
	apiobj.BaseResponse
	Data *QuestionResp `json:"data"`
}

// SubmitReviewAPIReq 提交复习 API 请求.
type SubmitReviewAPIReq struct {
	apiobj.BaseRequest
	Request SubmitReviewReq
}

// SubmitReviewAPIResp 提交复习 API 响应.
type SubmitReviewAPIResp struct {
	apiobj.BaseResponse
	Data *SubmitReviewResp `json:"data"`
}

// DueReviewAPIReq 待复习 API 请求.
type DueReviewAPIReq struct {
	apiobj.BaseRequest
	Request struct {
		Limit int `json:"limit"`
	}
}

// DueReviewAPIResp 待复习 API 响应.
type DueReviewAPIResp struct {
	apiobj.BaseResponse
	Data *DueReviewResp `json:"data"`
}

// StatsAPIReq 统计 API 请求.
type StatsAPIReq struct {
	apiobj.BaseRequest
}

// StatsAPIResp 统计 API 响应.
type StatsAPIResp struct {
	apiobj.BaseResponse
	Data *ProgressStats `json:"data"`
}

// ---------- Handler 方法 ----------

// LearnableBatch 获取用户可学的下一批新词.
func (h *Handler) LearnableBatch(ctx *gin.Context, req *LearnableBatchAPIReq, resp *LearnableBatchAPIResp) error {
	userID := grt.Uin(ctx)
	if userID == 0 {
		grt.BadRequest(ctx, "login required")
		return nil
	}
	data, err := h.svc.LearnableBatch(userID, req.Request.Limit)
	if err != nil {
		grt.InternalError(ctx, "get learnable words failed")
		return nil
	}
	resp.Data = data
	return nil
}

// WordDetail 获取单词详情.
func (h *Handler) WordDetail(ctx *gin.Context, req *WordDetailAPIReq, resp *WordDetailAPIResp) error {
	if req.Request.WordID == 0 {
		grt.BadRequest(ctx, "word_id is required")
		return nil
	}
	data, err := h.svc.WordDetail(req.Request.WordID)
	if err != nil {
		grt.InternalError(ctx, "get word detail failed")
		return nil
	}
	resp.Data = data
	return nil
}

// GenerateQuestion 为指定单词生成选择题.
func (h *Handler) GenerateQuestion(ctx *gin.Context, req *GenerateQuestionAPIReq, resp *GenerateQuestionAPIResp) error {
	if req.Request.WordID == 0 {
		grt.BadRequest(ctx, "word_id is required")
		return nil
	}
	data, err := h.svc.GenerateQuestion(req.Request.WordID)
	if err != nil {
		grt.InternalError(ctx, "generate question failed")
		return nil
	}
	resp.Data = data
	return nil
}

// SubmitReview 提交复习结果.
func (h *Handler) SubmitReview(ctx *gin.Context, req *SubmitReviewAPIReq, resp *SubmitReviewAPIResp) error {
	userID := grt.Uin(ctx)
	if userID == 0 {
		grt.BadRequest(ctx, "login required")
		return nil
	}
	if req.Request.WordID == 0 {
		grt.BadRequest(ctx, "word_id is required")
		return nil
	}
	now := time.Now()
	data, err := h.svc.SubmitReview(userID, &req.Request, now)
	if err != nil {
		grt.InternalError(ctx, "submit review failed")
		return nil
	}
	resp.Data = data
	return nil
}

// DueReview 获取待复习词列表.
func (h *Handler) DueReview(ctx *gin.Context, req *DueReviewAPIReq, resp *DueReviewAPIResp) error {
	userID := grt.Uin(ctx)
	if userID == 0 {
		grt.BadRequest(ctx, "login required")
		return nil
	}
	now := time.Now()
	data, err := h.svc.DueReviews(userID, now, req.Request.Limit)
	if err != nil {
		grt.InternalError(ctx, "get due reviews failed")
		return nil
	}
	resp.Data = data
	return nil
}

// Stats 获取学习统计.
func (h *Handler) Stats(ctx *gin.Context, req *StatsAPIReq, resp *StatsAPIResp) error {
	userID := grt.Uin(ctx)
	if userID == 0 {
		grt.BadRequest(ctx, "login required")
		return nil
	}
	now := time.Now()
	data, err := h.svc.Stats(userID, now)
	if err != nil {
		grt.InternalError(ctx, "get stats failed")
		return nil
	}
	resp.Data = data
	return nil
}
