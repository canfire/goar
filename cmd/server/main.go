package main

import (
	"net"
	"os"

	"github.com/canfire/goar/apis/runtime/server"
	"github.com/canfire/goar/app/words"
	"github.com/canfire/goar/app/words/admin"
	"github.com/canfire/goar/config"
	"github.com/canfire/goar/dbtools"
	"github.com/canfire/goar/lifecycle"
	"github.com/canfire/goar/logs"
)

func main() {
	// 1. 加载配置
	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "config.yaml"
	}
	cfg, err := config.LoadCoreConfig(cfgPath)
	if err != nil {
		logs.Fatalf("load config: %v", err)
	}

	// 2. 初始化日志
	logs.ReloadConfig("simple-learn", cfg.LogsConf)

	// 3. 初始化数据库
	if err := dbtools.InitMutilDBConn(cfg.MainConf.DatabaseConns); err != nil {
		logs.Fatalf("init db: %v", err)
	}
	db := dbtools.Std()

	// 4. 自动建表
	if err := words.InitDB(db); err != nil {
		logs.Fatalf("init words tables: %v", err)
	}

	// 5. 种子数据 (仅开发环境)
	if config.IsDev() {
		n, err := words.RunSeed(db)
		if err != nil {
			logs.Errorf("seed: %v", err)
		} else if n > 0 {
			logs.Infof("seeded %d basic words", n)
		}
	}

	// 6. 存储配置
	storageDir := envOrDefault("STORAGE_DIR", "./data/storage")
	addr := cfg.MainConf.HttpAddr
	if addr == "" {
		addr = ":8080"
	}
	publicURL := envOrDefault("PUBLIC_URL", "http://localhost"+addr+"/static")

	// 7. 创建路由 (App 端 + 管理端共用一个 Engine)
	appRouter := server.NewRouter("/v1/")
	words.RegisterRoutes(appRouter, db)

	// 8. 管理端路由注册到同一个 Engine 的 /admin/v1/ 前缀下
	adminCfg := admin.Config{
		PixabayKey:  os.Getenv("PIXABAY_KEY"),
		DeepSeekKey: os.Getenv("DEEPSEEK_KEY"),
		StorageDir:  storageDir,
		PublicURL:   publicURL,
	}
	adminGroup := appRouter.GinEngine().Group("/admin/v1")
	registerAdminOnGroup(adminGroup, db, adminCfg)

	// 9. 静态文件服务 (本地存储的图片/音频)
	appRouter.GinEngine().Static("/static", storageDir)

	// 10. 启动 HTTP 服务
	l, err := net.Listen("tcp", addr)
	if err != nil {
		logs.Fatalf("listen %s: %v", addr, err)
	}
	logs.Infof("server started on %s (env=%s)", addr, config.Env())
	logs.Infof("  app api:   http://localhost%s/v1/", addr)
	logs.Infof("  admin api: http://localhost%s/admin/v1/", addr)
	logs.Infof("  static:    http://localhost%s/static/", addr)

	if err := appRouter.Run(l); err != nil {
		logs.Fatalf("run: %v", err)
	}

	// 11. 等待退出信号
	lifecycle.Std().WaitExit()
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
