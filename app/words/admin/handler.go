package admin

import (
	"github.com/canfire/goar/apis/apiobj"
	grt "github.com/canfire/goar/apis/runtime"
	"github.com/canfire/goar/app/infra/pixabay"
	"github.com/canfire/goar/app/words"
	"github.com/gin-gonic/gin"
)

// Handler 管理端 HTTP 接口.
type Handler struct {
	svc *Service
}

// NewHandler 构造 Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ---------- 请求/响应结构 ----------

type DictLookupReq struct {
	apiobj.BaseRequest
	Request struct {
		Word string `json:"word"`
	}
}
type DictLookupResp struct {
	apiobj.BaseResponse
	Data *DictLookupResult `json:"data"`
}

type SearchImagesReq struct {
	apiobj.BaseRequest
	Request struct {
		Query   string `json:"query"`
		PerPage int    `json:"per_page"`
	}
}
type SearchImagesResp struct {
	apiobj.BaseResponse
	Data *pixabay.SearchResult `json:"data"`
}

type GenerateExamplesReq struct {
	apiobj.BaseRequest
	Request struct {
		Word       string   `json:"word"`
		Pos        string   `json:"pos"`
		KnownWords []string `json:"known_words"`
	}
}
type GenerateExamplesResp struct {
	apiobj.BaseResponse
	Data *LLMGenerateResult `json:"data"`
}

type SynthesizeAudioReq struct {
	apiobj.BaseRequest
	Request struct {
		WordID   uint   `json:"word_id"`
		Text     string `json:"text"`
		TextType string `json:"text_type"` // word / sentence
	}
}
type SynthesizeAudioResp struct {
	apiobj.BaseResponse
	Data struct {
		AudioURL string `json:"audio_url"`
	} `json:"data"`
}

type CreateWordReqAPI struct {
	apiobj.BaseRequest
	Request CreateWordReq
}
type CreateWordRespAPI struct {
	apiobj.BaseResponse
	Data *words.Word `json:"data"`
}

type PublishWordReq struct {
	apiobj.BaseRequest
	Request struct {
		WordID uint `json:"word_id"`
	}
}
type PublishWordResp struct {
	apiobj.BaseResponse
}

type ListWordsReq struct {
	apiobj.BaseRequest
	Request struct {
		Status string `json:"status"`
		Offset int    `json:"offset"`
		Limit  int    `json:"limit"`
	}
}
type ListWordsResp struct {
	apiobj.BaseResponse
	Data struct {
		Words []*words.Word `json:"words"`
		Total int64         `json:"total"`
	} `json:"data"`
}

// ---------- Handler 方法 ----------

// DictLookup 查询字典.
func (h *Handler) DictLookup(ctx *gin.Context, req *DictLookupReq, resp *DictLookupResp) error {
	if req.Request.Word == "" {
		grt.BadRequest(ctx, "word is required")
		return nil
	}
	data, err := h.svc.DictLookup(ctx, req.Request.Word)
	if err != nil {
		grt.InternalError(ctx, "dict lookup failed: "+err.Error())
		return nil
	}
	resp.Data = data
	return nil
}

// SearchImages 搜索图片.
func (h *Handler) SearchImages(ctx *gin.Context, req *SearchImagesReq, resp *SearchImagesResp) error {
	if req.Request.Query == "" {
		grt.BadRequest(ctx, "query is required")
		return nil
	}
	data, err := h.svc.SearchImages(ctx, req.Request.Query, req.Request.PerPage)
	if err != nil {
		grt.InternalError(ctx, "search images failed: "+err.Error())
		return nil
	}
	resp.Data = data
	return nil
}

// GenerateExamples LLM 生成例句.
func (h *Handler) GenerateExamples(ctx *gin.Context, req *GenerateExamplesReq, resp *GenerateExamplesResp) error {
	if req.Request.Word == "" {
		grt.BadRequest(ctx, "word is required")
		return nil
	}
	data, err := h.svc.GenerateExamples(ctx, req.Request.Word, req.Request.Pos, req.Request.KnownWords)
	if err != nil {
		grt.InternalError(ctx, "generate examples failed: "+err.Error())
		return nil
	}
	resp.Data = data
	return nil
}

// SynthesizeAudio TTS 合成音频.
func (h *Handler) SynthesizeAudio(ctx *gin.Context, req *SynthesizeAudioReq, resp *SynthesizeAudioResp) error {
	if req.Request.WordID == 0 || req.Request.Text == "" {
		grt.BadRequest(ctx, "word_id and text are required")
		return nil
	}
	url, err := h.svc.SynthesizeAndStore(ctx, req.Request.WordID, req.Request.Text, req.Request.TextType)
	if err != nil {
		grt.InternalError(ctx, "synthesize failed: "+err.Error())
		return nil
	}
	resp.Data.AudioURL = url
	return nil
}

// CreateWord 创建词条.
func (h *Handler) CreateWord(ctx *gin.Context, req *CreateWordReqAPI, resp *CreateWordRespAPI) error {
	if req.Request.Text == "" || req.Request.Pos == "" {
		grt.BadRequest(ctx, "text and pos are required")
		return nil
	}
	w, err := h.svc.CreateWord(ctx, &req.Request)
	if err != nil {
		grt.InternalError(ctx, "create word failed: "+err.Error())
		return nil
	}
	resp.Data = w
	return nil
}

// PublishWord 发布词条.
func (h *Handler) PublishWord(ctx *gin.Context, req *PublishWordReq, resp *PublishWordResp) error {
	if req.Request.WordID == 0 {
		grt.BadRequest(ctx, "word_id is required")
		return nil
	}
	if err := h.svc.PublishWord(ctx, req.Request.WordID); err != nil {
		grt.InternalError(ctx, "publish failed: "+err.Error())
		return nil
	}
	return nil
}

// ListWords 列表查询.
func (h *Handler) ListWords(ctx *gin.Context, req *ListWordsReq, resp *ListWordsResp) error {
	ws, total, err := h.svc.ListWords(ctx, req.Request.Status, req.Request.Offset, req.Request.Limit)
	if err != nil {
		grt.InternalError(ctx, "list words failed: "+err.Error())
		return nil
	}
	resp.Data.Words = ws
	resp.Data.Total = total
	return nil
}
