package v1

import (
	"campus-market-ddd/pkg/agent"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

type AgentHandler struct {
	agent *agent.Agent
}

func NewAgentHandler(a *agent.Agent) *AgentHandler {
	return &AgentHandler{agent: a}
}

// Ask AI Agent问答
// @Summary      AI Agent问答
// @Description  智能Agent可以自动调用计算器、商品搜索等工具来回答用户问题（需要登录）
// @Tags         AI模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      object{message=string}  true  "用户问题"
// @Success      200   {object}  response.Response  "Agent回复"
// @Failure      200   {object}  response.Response  "AI助手处理失败"
// @Router       /api/v1/ai/agent [post]
func (h *AgentHandler) Ask(c *gin.Context) {
	var req struct {
		Message string `json:"message" binding:"required,min=1,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	result, err := h.agent.Run(c.Request.Context(), req.Message)
	if err != nil {
		response.Fail(c, "AI助手处理失败:"+err.Error())
		return
	}

	response.Success(c, gin.H{"reply": result})
}
