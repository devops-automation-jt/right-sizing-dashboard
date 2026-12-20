package model

import "time"

// OptimizationRecord 对应数据库表 optimization_records
// 一个结构体 = 一条优化记录，结构体字段和表字段一一映射
type OptimizationRecord struct {
	ID              uint      `gorm:"primaryKey;column:id" json:"id"`
	Namespace       string    `gorm:"column:namespace" json:"namespace"`
	DeploymentName  string    `gorm:"column:deployment_name" json:"deployment_name"`
	OldCPU          string    `gorm:"column:old_cpu" json:"old_cpu"`
	OldMemory       string    `gorm:"column:old_memory" json:"old_memory"`
	NewCPU          string    `gorm:"column:new_cpu" json:"new_cpu"`
	NewMemory       string    `gorm:"column:new_memory" json:"new_memory"`
	P95CPUUsage     float64   `gorm:"column:p95_cpu_usage" json:"p95_cpu_usage"`
	P95MemoryUsage  float64   `gorm:"column:p95_memory_usage" json:"p95_memory_usage"`
	Status          string    `gorm:"column:status" json:"status"`
	FailReason      string    `gorm:"column:fail_reason" json:"fail_reason"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName 指定对应的数据库表名
func (OptimizationRecord) TableName() string {
	return "optimization_records"
}
