package service

import (
	"right-sizing-backend/config"
	"right-sizing-backend/internal/model"
)

// RecordService 优化记录相关业务逻辑
type RecordService struct{}

// NewRecordService 构造 service，后续方便注入、测试
func NewRecordService() *RecordService {
	return &RecordService{}
}

// List 查询全部优化记录，按创建时间倒序
func (s *RecordService) List() ([]model.OptimizationRecord, error) {
	var list []model.OptimizationRecord
	err := config.DB.Order("created_at desc").Find(&list).Error
	return list, err
}
