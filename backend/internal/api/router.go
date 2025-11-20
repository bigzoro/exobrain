package api

import (
	"exobrain/backend/internal/service"
	"exobrain/backend/internal/vec"

	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/middleware"
	"exobrain/backend/internal/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func BuildRouter(cfg *config.Config) *gin.Engine {
	// 确保表结构最新（幂等）
	_ = models.AutoMigrate(db.DB())

	_ = service.RegisterPromiseCallbacks(db.DB())

	vec.Init()

	// 启动建议推送后台检查器
	service.StartBackgroundChecker()

	r := gin.New()
	
	// 请求ID中间件（最先添加）
	r.Use(middleware.RequestID())
	
	// 日志中间件
	r.Use(middleware.Logger())
	
	// 使用增强的恢复中间件（带日志）
	r.Use(middleware.Recovery())
	
	// 使用统一错误处理中间件
	r.Use(middleware.ErrorHandler())

	// 配置CORS
	corsConfig := buildCORSConfig(cfg)
	r.Use(cors.New(corsConfig))

	api := r.Group("/api")
	{
		// 健康检查端点
		api.GET("/health", handleHealth)
		
		// 对认证相关接口应用更严格的限流
		authGroup := api.Group("")
		authGroup.Use(middleware.AuthRateLimit())
		// 认证相关（无需认证，但需要限流）
		mountAuth(authGroup)
		
		// 其他接口应用普通限流
		api.Use(middleware.RateLimit(0, 0)) // 使用默认限流配置

		// 已有模块
		mountNotes(api, cfg)
		mountNotesPage(api)
		mountNoteLinks(api)
		mountFolders(api)
		mountReminders(api)
		mountRemindersPage(api)

		mountChat(api)
		mountChatThreads(api)
		mountSearch(api, cfg)
		mountChatAgent(api, cfg)
		mountChatAsk(api, cfg)
		mountGraph(api)
		mountTimeline(api)

		mountPeople(api)
		mountPromises(api)
		mountPeopleExtra(api)
		mountSettings(api)
		mountDigest(api)
		mountCalendar(api)

		mountIngest(api, cfg)
		// 统一的图片识别功能（合并OCR和聊天截图）
		mountImageRecognize(api, cfg)
		mountKnowledge(api)
		mountKnowledgeHybrid(api)
		mountReview(api)
		mountVector(api, cfg)
		mountSuggestions(api)
		mountPattern(api)
		mountTags(api)
		mountExport(api)
		
		// AI能力增强
		mountActiveSuggestions(api, cfg)
		mountUserHabits(api, cfg)
		mountAIEnhanced(api, cfg)
		
		// 数据分析和洞察
		mountAnalytics(api, cfg)
		
		// 移动端专属功能
		mountLocation(api, cfg)
		mountSensor(api, cfg)
		mountWidgets(api)
		
		// 执行引擎和工作流
		mountWorkflow(api, cfg)
		
		// 推送通知
		mountPush(api)
		
		// 语音指令
		mountVoiceCommand(api, cfg)
	}

	return r
}
