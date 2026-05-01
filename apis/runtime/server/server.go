package server

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/canfire/goar/apis/runtime/auth"
	"github.com/canfire/goar/apis/runtime/middleware"
	"github.com/canfire/goar/config"
	"github.com/canfire/goar/lifecycle"
	"github.com/canfire/goar/logs"
)

const (
	PrefixAPIV1      = "/v1/"
	PrefixAPIDefault = "/v1/"
)

type MethodFunc func(relativePath string, handlers ...gin.HandlerFunc) gin.IRoutes

type Router struct {
	eng      *gin.Engine
	l        net.Listener
	lc       *lifecycle.LifeCycle
	Prefix   string
	prefixes []string
	pgr      *gin.RouterGroup

	routerMap   map[string]interface{}
	routeGroups map[string]*gin.RouterGroup

	*authInjectors
}

type RouterOption func(*Router)

func WithPrefixes(prefixes []string) RouterOption {
	return func(svr *Router) {
		if svr == nil {
			return
		}
		uniquePrefixes := make(map[string]struct{})
		if svr.Prefix != "" {
			uniquePrefixes[svr.Prefix] = struct{}{}
		}
		for _, p := range prefixes {
			if p != "" {
				uniquePrefixes[p] = struct{}{}
			}
		}
		svr.prefixes = make([]string, 0, len(uniquePrefixes))
		for p := range uniquePrefixes {
			svr.prefixes = append(svr.prefixes, p)
		}
	}
}

func WithMiddleware(middleware ...gin.HandlerFunc) RouterOption {
	return func(svr *Router) {
		svr.eng.Use(middleware...)
	}
}

func NewRouter(apiPrefix string, opts ...RouterOption) *Router {
	if apiPrefix == "" {
		apiPrefix = PrefixAPIDefault
	}
	svr := &Router{
		eng:         gin.New(),
		lc:          lifecycle.Std(),
		Prefix:      apiPrefix,
		routerMap:   map[string]interface{}{},
		routeGroups: map[string]*gin.RouterGroup{},
		authInjectors: &authInjectors{
			injectors: map[string]auth.InjectorFunc{},
			defaultInjector: func(ctx *gin.Context, ls *auth.LoginStatus) error {
				return nil
			},
		},
	}
	svr.router()
	for _, opt := range opts {
		opt(svr)
	}
	if len(svr.prefixes) == 0 {
		svr.prefixes = []string{svr.Prefix}
	}
	if config.Conf().MainConf.Env != "test" {
		gin.SetMode(gin.ReleaseMode)
	}
	for _, p := range svr.prefixes {
		svr.routeGroups[p] = svr.eng.Group(p)
	}
	svr.pgr = svr.eng.Group(apiPrefix)
	return svr
}

func (svr *Router) Run(l net.Listener) error {
	svr.l = l
	go func() {
		if err := http.Serve(l, svr.eng); err != nil {
			logs.Errorf("http.Serve error: %v", err)
		}
		svr.lc.Exit()
	}()
	return nil
}

func (svr *Router) GinEngine() *gin.Engine { return svr.eng }

func (svr *Router) router() {
	svr.eng.Use(middleware.CORS())
	svr.eng.Use(middleware.CustomerHeader())
	svr.eng.Use(middleware.Logger(".Ping"))
	svr.eng.Use(middleware.Recovery())
	svr.eng.Use(middleware.LoginStatus())
	svr.eng.Use(middleware.AcceptLanguage())
	svr.eng.Use(svr.Inject)
	svr.eng.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "The incorrect API route.")
	})
}

func (svr *Router) Any(action string, hdrs ...interface{}) {
	svr.routerMap[action] = nil
	for _, pg := range svr.routeGroups {
		P(pg.Any, action, hdrs...)
	}
}

func (svr *Router) P(action string, hdrs ...interface{}) {
	svr.routerMap[action] = nil
	for _, pg := range svr.routeGroups {
		P(pg.POST, action, hdrs...)
	}
}

func (svr *Router) G(action string, hdrs ...interface{}) {
	svr.routerMap[action] = nil
	for _, pg := range svr.routeGroups {
		P(pg.GET, action, hdrs...)
	}
}

func (svr *Router) PRequireLogin(action string, hdrs ...interface{}) {
	newhdrs := append([]interface{}{middleware.AuthMiddleWare}, hdrs...)
	svr.P(action, newhdrs...)
}

func (svr *Router) PRequireEmployee(action string, hdrs ...interface{}) {
	newhdrs := append([]interface{}{middleware.AuthMiddleWareEmployee}, hdrs...)
	svr.P(action, newhdrs...)
}

func (svr *Router) GRequireLogin(action string, hdrs ...interface{}) {
	newhdrs := append([]interface{}{middleware.AuthMiddleWare}, hdrs...)
	svr.G(action, newhdrs...)
}

func P(mf MethodFunc, action string, hdrs ...interface{}) {
	ginhdrs := make([]gin.HandlerFunc, 0, len(hdrs))
	for _, hdr := range hdrs {
		if hf, ok := hdr.(func(*gin.Context)); ok {
			ginhdrs = append(ginhdrs, hf)
		} else if hf, ok := hdr.(gin.HandlerFunc); ok {
			ginhdrs = append(ginhdrs, hf)
		} else if hf, ok := hdr.(func(http.ResponseWriter, *http.Request)); ok {
			ginhdrs = append(ginhdrs, transHttp(hf))
		} else if hf, ok := hdr.(http.HandlerFunc); ok {
			ginhdrs = append(ginhdrs, transHttp(hf))
		} else if hf, ok := hdr.(http.Handler); ok {
			ginhdrs = append(ginhdrs, transHttpHdr(hf))
		} else {
			ginhdrs = append(ginhdrs, transAPI(hdr))
		}
	}
	mf(action, ginhdrs...)
}