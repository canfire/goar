package runtime

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/canfire/goar/apis/apiobj"
	"github.com/canfire/goar/apis/constants"
	"github.com/canfire/goar/apis/errcode"
	"github.com/canfire/goar/config"
)

func ResponseMessage(ctx *gin.Context, code uint32, msgs ...interface{}) {
	msg := formatMessage(msgs...)
	ctx.Set(constants.CtxKeyCode, int(code))
	ctx.AbortWithStatusJSON(http.StatusOK, apiobj.BaseResponse{
		Code:      code,
		Message:   msg,
		Env:       config.Conf().MainConf.Env,
		RequestID: ctx.GetString(constants.CtxKeyRequestID),
	})
}

func Success(ctx *gin.Context, msgs ...interface{}) {
	ResponseMessage(ctx, errcode.CodeOK, msgs...)
}

func BadRequest(ctx *gin.Context, msgs ...interface{}) {
	ResponseMessage(ctx, errcode.ErrCode_BadRequest, msgs...)
}

func InternalError(ctx *gin.Context, msgs ...interface{}) {
	ResponseMessage(ctx, errcode.ErrCode_InternalError, msgs...)
}

func BadRequestWithCode(ctx *gin.Context, code uint32, msgs ...interface{}) {
	ResponseMessage(ctx, code, msgs...)
}

func InternalErrorWithCode(ctx *gin.Context, code uint32, msgs ...interface{}) {
	ResponseMessage(ctx, code, msgs...)
}

func formatMessage(msgs ...interface{}) string {
	if len(msgs) == 0 {
		return ""
	}
	if len(msgs) == 1 {
		return fmt.Sprint(msgs[0])
	}
	if format, ok := msgs[0].(string); ok {
		return fmt.Sprintf(format, msgs[1:]...)
	}
	return fmt.Sprint(msgs...)
}