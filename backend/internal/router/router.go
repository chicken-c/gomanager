package router

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "github.com/gomanager/gomanager/docs"
	"github.com/gomanager/gomanager/internal/config"
	"github.com/gomanager/gomanager/internal/handler"
	"github.com/gomanager/gomanager/internal/middleware"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/internal/scheduler"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/jwt"
	"github.com/gomanager/gomanager/pkg/storage"
	"github.com/gomanager/gomanager/pkg/validator"
)

// App 聚合运行时核心组件，供 main.go 启停与集成测试复用
type App struct {
	Engine    *gin.Engine
	Scheduler *scheduler.Scheduler
	JWT       *jwt.Manager
}

// Build 组装全量 Repository -> Service -> Handler -> Middleware -> Router 依赖图
func Build(cfg *config.Config, db *gorm.DB, c cache.Cache, store storage.Storage) *App {
	validator.Init()
	if cfg.App.Mode != "" {
		gin.SetMode(cfg.App.Mode)
	}

	jwtMgr := jwt.NewManager(
		cfg.JWT.Secret,
		cfg.JWT.Issuer,
		cfg.JWT.AccessTTL(),
		cfg.JWT.RefreshTTL(),
	)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	dictRepo := repository.NewDictRepository(db)
	fileRepo := repository.NewFileRepository(db)
	noticeRepo := repository.NewNoticeRepository(db)
	cronRepo := repository.NewCronJobRepository(db)
	dashRepo := repository.NewDashboardRepository(db)

	// Scheduler
	sch := scheduler.New(cronRepo, auditRepo, dashRepo, db, c)

	// Services
	authSvc := service.NewAuthService(userRepo, menuRepo, c, jwtMgr)
	userSvc := service.NewUserService(userRepo, roleRepo, c)
	userExcelSvc := service.NewUserExcelService(userRepo, roleRepo, cfg.Excel.MaxImportRows, cfg.Excel.DefaultPassword)
	roleSvc := service.NewRoleService(roleRepo, menuRepo, c)
	menuSvc := service.NewMenuService(menuRepo, c)
	auditSvc := service.NewAuditService(auditRepo)
	dictSvc := service.NewDictService(dictRepo, c)
	fileSvc := service.NewFileService(fileRepo, store, cfg.Storage.MaxSizeMB)
	noticeSvc := service.NewNoticeService(noticeRepo)
	cronSvc := service.NewCronService(cronRepo, sch)
	dashSvc := service.NewDashboardService(dashRepo)

	// Handlers
	healthH := handler.NewHealthHandler(db, c)
	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc, userExcelSvc)
	roleH := handler.NewRoleHandler(roleSvc)
	menuH := handler.NewMenuHandler(menuSvc)
	auditH := handler.NewAuditHandler(auditSvc)
	dictH := handler.NewDictHandler(dictSvc)
	fileH := handler.NewFileHandler(fileSvc)
	noticeH := handler.NewNoticeHandler(noticeSvc)
	cronH := handler.NewCronHandler(cronSvc)
	dashH := handler.NewDashboardHandler(dashSvc)

	r := gin.New()
	r.Use(
		middleware.TraceID(),
		middleware.Recovery(),
		middleware.AccessLog(),
		middleware.CORS(cfg.App.CORSAllowOrigins),
	)

	// 本地存储静态文件访问目录
	if cfg.Storage.Driver == "" || cfg.Storage.Driver == "local" {
		r.Static(cfg.Storage.Local.URLPrefix, cfg.Storage.Local.BaseDir)
	}

	// 健康探针与 Swagger UI
	r.GET("/healthz", healthH.Healthz)
	r.GET("/readyz", healthH.Readyz)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	perm := func(code string) gin.HandlerFunc {
		return middleware.RequirePerm(authSvc, code)
	}
	audit := func(module, action string) gin.HandlerFunc {
		return middleware.AuditLog(auditSvc, module, action)
	}

	v1 := r.Group("/api/v1")
	{
		// 公开认证接口
		v1.POST("/auth/login", audit("auth", "login"), authH.Login)
		v1.POST("/auth/refresh", authH.Refresh)
	}

	// 需登录态保护的接口分组
	authed := v1.Group("", middleware.JWTAuth(jwtMgr, authSvc))
	{
		// 个人会话与公共登录态接口
		authed.POST("/auth/logout", audit("auth", "logout"), authH.Logout)
		authed.GET("/auth/me", authH.Me)
		authed.PUT("/auth/password", audit("auth", "change_password"), authH.ChangePassword)
		authed.GET("/menus/my", menuH.My)
		authed.GET("/notices/my", noticeH.ListMy)
		authed.POST("/notices/:id/read", noticeH.MarkRead)
		authed.GET("/dict/items/:typeCode", dictH.ListItemsByCode)

		// P0 · 用户管理 + Excel 导入导出
		users := authed.Group("/users")
		{
			users.GET("", perm("sys:user:list"), userH.List)
			users.GET("/export", perm("sys:user:export"), audit("user", "export"), userH.Export)
			users.GET("/import-template", perm("sys:user:import"), userH.DownloadImportTemplate)
			users.POST("/import", perm("sys:user:import"), audit("user", "import"), userH.Import)
			users.GET("/:id", perm("sys:user:list"), userH.GetByID)
			users.POST("", perm("sys:user:create"), audit("user", "create"), userH.Create)
			users.PUT("/:id", perm("sys:user:update"), audit("user", "update"), userH.Update)
			users.DELETE("/:id", perm("sys:user:delete"), audit("user", "delete"), userH.Delete)
			users.PUT("/:id/status", perm("sys:user:update"), audit("user", "update_status"), userH.UpdateStatus)
			users.PUT("/:id/reset-password", perm("sys:user:reset-pwd"), audit("user", "reset_password"), userH.ResetPassword)
			users.PUT("/:id/roles", perm("sys:user:assign-role"), audit("user", "assign_roles"), userH.AssignRoles)
		}

		// P0 · 角色管理
		roles := authed.Group("/roles")
		{
			roles.GET("", perm("sys:role:list"), roleH.List)
			roles.GET("/all", perm("sys:role:list"), roleH.ListAll)
			roles.POST("", perm("sys:role:create"), audit("role", "create"), roleH.Create)
			roles.PUT("/:id", perm("sys:role:update"), audit("role", "update"), roleH.Update)
			roles.DELETE("/:id", perm("sys:role:delete"), audit("role", "delete"), roleH.Delete)
			roles.GET("/:id/menus", perm("sys:role:list"), roleH.GetMenus)
			roles.PUT("/:id/menus", perm("sys:role:assign-menu"), audit("role", "assign_menus"), roleH.AssignMenus)
		}

		// P1 · 菜单管理
		menus := authed.Group("/menus")
		{
			menus.GET("/tree", perm("sys:menu:list"), menuH.Tree)
			menus.POST("", perm("sys:menu:create"), audit("menu", "create"), menuH.Create)
			menus.PUT("/:id", perm("sys:menu:update"), audit("menu", "update"), menuH.Update)
			menus.DELETE("/:id", perm("sys:menu:delete"), audit("menu", "delete"), menuH.Delete)
		}

		// P1 · 操作审计日志
		audits := authed.Group("/audit-logs")
		{
			audits.GET("", perm("sys:audit:list"), auditH.List)
			audits.GET("/:id", perm("sys:audit:list"), auditH.GetByID)
		}

		// P1 · 数据字典
		dict := authed.Group("/dict")
		{
			dict.GET("/types", perm("sys:dict:list"), dictH.ListTypes)
			dict.POST("/types", perm("sys:dict:create"), audit("dict", "create_type"), dictH.CreateType)
			dict.PUT("/types/:id", perm("sys:dict:update"), audit("dict", "update_type"), dictH.UpdateType)
			dict.DELETE("/types/:id", perm("sys:dict:delete"), audit("dict", "delete_type"), dictH.DeleteType)
			dict.GET("/types/:typeId/items", perm("sys:dict:list"), dictH.ListItemsByTypeID)
			dict.POST("/items", perm("sys:dict:create"), audit("dict", "create_item"), dictH.CreateItem)
			dict.PUT("/items/:id", perm("sys:dict:update"), audit("dict", "update_item"), dictH.UpdateItem)
			dict.DELETE("/items/:id", perm("sys:dict:delete"), audit("dict", "delete_item"), dictH.DeleteItem)
		}

		// P1 · 文件管理
		files := authed.Group("/files")
		{
			files.POST("/upload", perm("sys:file:upload"), audit("file", "upload"), fileH.Upload)
			files.GET("", perm("sys:file:list"), fileH.List)
			files.DELETE("/:id", perm("sys:file:delete"), audit("file", "delete"), fileH.Delete)
		}

		// P2 · 通知公告
		notices := authed.Group("/notices")
		{
			notices.GET("", perm("sys:notice:list"), noticeH.List)
			notices.POST("", perm("sys:notice:create"), audit("notice", "create"), noticeH.Create)
			notices.PUT("/:id", perm("sys:notice:update"), audit("notice", "update"), noticeH.Update)
			notices.PUT("/:id/publish", perm("sys:notice:publish"), audit("notice", "publish"), noticeH.Publish)
			notices.PUT("/:id/revoke", perm("sys:notice:publish"), audit("notice", "revoke"), noticeH.Revoke)
			notices.DELETE("/:id", perm("sys:notice:delete"), audit("notice", "delete"), noticeH.Delete)
		}

		// P2 · 定时任务
		cronJobs := authed.Group("/cron-jobs")
		{
			cronJobs.GET("", perm("sys:job:list"), cronH.List)
			cronJobs.POST("", perm("sys:job:create"), audit("cron", "create"), cronH.Create)
			cronJobs.PUT("/:id", perm("sys:job:update"), audit("cron", "update"), cronH.Update)
			cronJobs.DELETE("/:id", perm("sys:job:delete"), audit("cron", "delete"), cronH.Delete)
			cronJobs.PUT("/:id/status", perm("sys:job:update"), audit("cron", "update_status"), cronH.UpdateStatus)
			cronJobs.POST("/:id/run", perm("sys:job:run"), audit("cron", "run_now"), cronH.RunNow)
			cronJobs.GET("/:id/logs", perm("sys:job:list"), cronH.ListLogs)
		}

		// P2 · 数据统计看板
		authed.GET("/dashboard/overview", perm("sys:dashboard:view"), dashH.Overview)
	}

	return &App{
		Engine:    r,
		Scheduler: sch,
		JWT:       jwtMgr,
	}
}
