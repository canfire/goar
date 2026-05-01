package runtime

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/canfire/goar/apis/constants"
	"github.com/canfire/goar/apis/runtime/auth"
	"github.com/canfire/goar/config"
)

func Uin(ctx *gin.Context) uint {
	return ctx.GetUint(constants.CtxKeyUin)
}

func LoginStatus(ctx *gin.Context) *auth.LoginStatus {
	val, _ := ctx.Get(constants.CtxKeyLoginStatus)
	ls, ok := val.(*auth.LoginStatus)
	if !ok {
		return &auth.LoginStatus{}
	}
	return ls
}

func RequestID(ctx *gin.Context) string {
	return ctx.GetString(constants.CtxKeyRequestID)
}

func Env() string {
	return config.Conf().MainConf.Env
}

func GetRealIP(req *http.Request) string {
	ip := req.Header.Get("X-Real-Ip")
	if ip == "" {
		ip = req.Header.Get("X-Forwarded-For")
	}
	if ip == "" {
		ip, _, _ = net.SplitHostPort(req.RemoteAddr)
	}
	if strings.Contains(ip, ",") {
		ip = strings.Split(ip, ",")[0]
	}
	return strings.TrimSpace(ip)
}