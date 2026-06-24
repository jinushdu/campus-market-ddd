// 创建 API Handler
package v1

import (
	"campus-market-ddd/pkg/llm"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	llmClient llm.LLMClient
}

func NewAIHandler(llmClient llm.LLMClient) *AIHandler {
	return &AIHandler{llmClient: llmClient}
}

// Chat 与AI对话
// @Summary      与AI对话
// @Description  调用通义千问大模型进行对话（需要登录）
// @Tags         AI模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      object{message=string}  true  "对话内容"
// @Success      200   {object}  response.Response  "AI回复"
// @Failure      200   {object}  response.Response  "AI服务暂时不可用"
// @Router       /api/v1/ai/chat [post]
func (h *AIHandler) Chat(c *gin.Context) {
	var req struct {
		Message string `json:"message" binding:"required,min=1,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误："+err.Error())
		return
	}

	reply, err := h.llmClient.Chat(
		c.Request.Context(),
		"你是一个友好的校园助手，帮助用户解决校园生活中的问题。请用中文回答。",
		req.Message,
	)
	if err != nil {
		response.Fail(c, "AI服务暂时不可用，请稍后重试")
		return
	}

	response.Success(c, gin.H{"reply": reply})
}
