package api

import (
	"net/http"

	"encoding/json"

	"exobrain/backend/internal/action"
	"exobrain/backend/internal/config"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/workflow"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func mountWorkflow(g *gin.RouterGroup, cfg *config.Config) {
	// 注册所有工具
	emailTool := action.NewEmailTool(cfg)
	action.Register(emailTool)
	
	httpTool := action.NewHTTPTool()
	action.Register(httpTool)
	
	webhookTool := action.NewWebhookTool()
	action.Register(webhookTool)
	
	notificationTool := action.NewNotificationTool()
	action.Register(notificationTool)
	
	smsTool := action.NewSMSTool()
	action.Register(smsTool)
	
	wechatTool := action.NewWeChatTool()
	action.Register(wechatTool)
	
	calendarTool := action.NewCalendarTool()
	action.Register(calendarTool)
	// 工作流管理
	g.POST("/workflows", createWorkflow)
	g.GET("/workflows", listWorkflows)
	g.GET("/workflows/:id", getWorkflow)
	g.PATCH("/workflows/:id", updateWorkflow)
	g.DELETE("/workflows/:id", deleteWorkflow)
	
	// 工作流执行
	g.POST("/workflows/:id/execute", executeWorkflow)
	g.GET("/workflows/:id/executions", listWorkflowExecutions)
	
	// 触发器管理
	g.POST("/triggers", createTrigger)
	g.GET("/triggers", listTriggers)
	g.DELETE("/triggers/:id", deleteTrigger)
	
	// 工具管理
	g.GET("/tools", listTools)
	g.POST("/tools/:name/execute", executeTool)
}

func createWorkflow(c *gin.Context) {
	var req struct {
		Name        string                 `json:"name" binding:"required"`
		Description string                 `json:"description"`
		Definition  map[string]interface{} `json:"definition" binding:"required"`
		Enabled     bool                   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	userID := getUserID(c)
	
	// 将map转换为JSON
	definitionJSON, err := json.Marshal(req.Definition)
	if err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR("无效的工作流定义"))
		return
	}
	
	wf := models.Workflow{
		UserID:     userID,
		Name:       req.Name,
		Description: req.Description,
		Definition: datatypes.JSON(definitionJSON),
		Enabled:    req.Enabled,
	}
	
	if err := db.DB().Create(&wf).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(wf))
}

func listWorkflows(c *gin.Context) {
	userID := getUserID(c)
	
	var workflows []models.Workflow
	if err := db.DB().Where("user_id = ?", userID).Find(&workflows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(workflows))
}

func getWorkflow(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
		return
	}
	
	userID := getUserID(c)
	
	var wf models.Workflow
	if err := db.DB().Where("id = ? AND user_id = ?", id, userID).First(&wf).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, resp.ERR("not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(wf))
}

func updateWorkflow(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
		return
	}
	
	userID := getUserID(c)
	
	var wf models.Workflow
	if err := db.DB().Where("id = ? AND user_id = ?", id, userID).First(&wf).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, resp.ERR("not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	var req struct {
		Name        *string                 `json:"name"`
		Description *string                 `json:"description"`
		Definition  *map[string]interface{} `json:"definition"`
		Enabled     *bool                   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Definition != nil {
		updates["definition"] = *req.Definition
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	
	if len(updates) > 0 {
		if err := db.DB().Model(&wf).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
			return
		}
	}
	
	c.JSON(http.StatusOK, resp.OK(wf))
}

func deleteWorkflow(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
		return
	}
	
	userID := getUserID(c)
	
	if err := db.DB().Where("id = ? AND user_id = ?", id, userID).Delete(&models.Workflow{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK("deleted"))
}

func executeWorkflow(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
		return
	}
	
	var req struct {
		Params map[string]interface{} `json:"params"`
	}
	_ = c.ShouldBindJSON(&req)
	
	// 检查工作流是否存在且启用
	var wf models.Workflow
	if err := db.DB().First(&wf, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, resp.ERR("workflow not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	if !wf.Enabled {
		c.JSON(http.StatusBadRequest, resp.ERR("workflow is disabled"))
		return
	}
	
	engine := workflow.NewEngine(db.DB())
	exec, err := engine.Execute(c.Request.Context(), uint(id), req.Params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(exec))
}

func listWorkflowExecutions(c *gin.Context) {
	workflowID := parseIntDefault(c.Query("workflow_id"), 0)
	limit := parseIntDefault(c.Query("limit"), 20)
	
	query := db.DB().Model(&models.WorkflowExecution{})
	if workflowID > 0 {
		query = query.Where("workflow_id = ?", workflowID)
	}
	
	var executions []models.WorkflowExecution
	if err := query.Order("id DESC").Limit(limit).Find(&executions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(executions))
}

func listTools(c *gin.Context) {
	tools := action.List()
	
	toolList := make([]map[string]interface{}, 0, len(tools))
	for _, tool := range tools {
		toolList = append(toolList, map[string]interface{}{
			"name":        tool.Name(),
			"description": tool.Description(),
		})
	}
	
	c.JSON(http.StatusOK, resp.OK(toolList))
}

func executeTool(c *gin.Context) {
	toolName := c.Param("name")
	
	var req struct {
		Params map[string]interface{} `json:"params" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	result, err := action.ExecuteTool(c.Request.Context(), toolName, req.Params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(result))
}

func createTrigger(c *gin.Context) {
	var req struct {
		Type       string                 `json:"type" binding:"required"`
		Config     map[string]interface{} `json:"config" binding:"required"`
		WorkflowID uint                   `json:"workflow_id" binding:"required"`
		Enabled    bool                   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR(err.Error()))
		return
	}
	
	userID := getUserID(c)
	
	// 将map转换为JSON
	configJSON, err := json.Marshal(req.Config)
	if err != nil {
		c.JSON(http.StatusBadRequest, resp.ERR("无效的触发器配置"))
		return
	}
	
	trigger := models.Trigger{
		UserID:     userID,
		Type:       req.Type,
		Config:     datatypes.JSON(configJSON),
		WorkflowID: req.WorkflowID,
		Enabled:    req.Enabled,
	}
	
	if err := db.DB().Create(&trigger).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(trigger))
}

func listTriggers(c *gin.Context) {
	userID := getUserID(c)
	
	var triggers []models.Trigger
	if err := db.DB().Where("user_id = ?", userID).Find(&triggers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK(triggers))
}

func deleteTrigger(c *gin.Context) {
	id := parseIntDefault(c.Param("id"), 0)
	if id <= 0 {
		c.JSON(http.StatusBadRequest, resp.ERR("invalid id"))
		return
	}
	
	userID := getUserID(c)
	
	if err := db.DB().Where("id = ? AND user_id = ?", id, userID).Delete(&models.Trigger{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, resp.ERR(err.Error()))
		return
	}
	
	c.JSON(http.StatusOK, resp.OK("deleted"))
}

