package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"right-sizing-backend/internal/response"
	"right-sizing-backend/internal/service"
)

// RecordController 优化记录接口层：只处理 http 请求和返回，业务逻辑下沉到 service
type RecordController struct {
	recordService *service.RecordService
}

// NewRecordController 构造 controller

func NewRecordController() *RecordController {
	return &RecordController{
		recordService: service.NewRecordService(),
	}
}

// List  GET /api/records
func (ctrl *RecordController) List(c *gin.Context) {
	list, err := ctrl.recordService.List()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "查询记录失败")
		return
	}
	response.Success(c, list)
}
