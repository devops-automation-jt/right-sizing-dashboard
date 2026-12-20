package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"right-sizing-backend/internal/response"
	"right-sizing-backend/internal/service"
)

// RecommendController 资源推荐接口层
type RecommendController struct {
	promService *service.PromService
}

// NewRecommendController 构造 controller
func NewRecommendController() *RecommendController {
	return &RecommendController{
		promService: service.NewPromService(),
	}
}

// Recommend  GET /api/recommendation?deployment_name=xxx
func (ctrl *RecommendController) Recommend(c *gin.Context) {
	deploymentName := c.Query("deployment_name")
	if deploymentName == "" {
		response.Fail(c, http.StatusBadRequest, "deployment_name 不能为空")
		return
	}

	result, err := ctrl.promService.GetRecommendation(deploymentName)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "推荐计算失败")
		return
	}

	response.Success(c, result)
}
