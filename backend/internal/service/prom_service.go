package service

import (
	"fmt"
	"time"
)

// RecommendResult 资源推荐结果，对应 /api/recommendation 返回的 data
type RecommendResult struct {
	DeploymentName    string          `json:"deployment_name"`
	CurrentConfig     ResourceConfig  `json:"current_config"`
	RecommendedConfig ResourceConfig  `json:"recommended_config"`
	MetricsAnalysis   MetricsAnalysis `json:"metrics_analysis"`
	EstimatedSavings  string          `json:"estimated_savings"`
	EvaluateTime      string          `json:"evaluate_time"`
}

// ResourceConfig 一组 CPU / 内存请求配置
type ResourceConfig struct {
	CPURequest    string `json:"cpu_request"`
	MemoryRequest string `json:"memory_request"`
}

// MetricsAnalysis P95 指标分析与安全冗余
type MetricsAnalysis struct {
	CPUP95Usage    string `json:"cpu_p95_usage"`
	MemoryP95Usage string `json:"memory_p95_usage"`
	SafeBuffer     string `json:"safe_buffer"`
}

// PromService 对接 Prometheus，拉取指标并计算 P95 利用率
type PromService struct{}

// NewPromService 构造 service
func NewPromService() *PromService {
	return &PromService{}
}

// GetRecommendation 根据应用名生成资源推荐建议（当前为 mock 假数据）
// TODO:
func (s *PromService) GetRecommendation(deploymentName string) (*RecommendResult, error) {
	result := &RecommendResult{
		DeploymentName: deploymentName,
		CurrentConfig: ResourceConfig{
			CPURequest:    "2000m",
			MemoryRequest: "4096Mi",
		},
		RecommendedConfig: ResourceConfig{
			CPURequest:    "300m",
			MemoryRequest: "1024Mi",
		},
		MetricsAnalysis: MetricsAnalysis{
			CPUP95Usage:    "250m",
			MemoryP95Usage: "800Mi",
			SafeBuffer:     "20%",
		},
		EstimatedSavings: "85%",
		EvaluateTime:     time.Now().Format(time.RFC3339),
	}
	return result, nil
}

// GetP95CPUUsage 查询指定 deployment 的 CPU P95 利用率（0~1）
// TODO: 后面接入 prometheus client，用 PromQL 计算 P95
func (s *PromService) GetP95CPUUsage(namespace, deployment string) (float64, error) {
	return 0, fmt.Errorf("prometheus 查询逻辑待实现")
}

// GetP95MemoryUsage 查询指定 deployment 的内存 P95 利用率（0~1）
// TODO: 后面接入 prometheus client，用 PromQL 计算 P95
func (s *PromService) GetP95MemoryUsage(namespace, deployment string) (float64, error) {
	return 0, fmt.Errorf("prometheus 查询逻辑待实现")
}
