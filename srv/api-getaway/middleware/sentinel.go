package middleware

import (
	"encoding/json"
	"log"
	"os"
	"sync"

	sentinel "github.com/alibaba/sentinel-golang/api"
	"github.com/alibaba/sentinel-golang/core/config"
	"github.com/alibaba/sentinel-golang/core/flow"
	"github.com/alibaba/sentinel-golang/core/hotspot"
	"github.com/alibaba/sentinel-golang/core/system"
)

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	Enabled      bool                `json:"enabled"`
	GlobalQPS    float64             `json:"global_qps"`
	Apis         []APIRateLimit      `json:"apis"`
	SystemRule   *SystemRuleConfig   `json:"system_rule"`
	HotspotRules []HotspotRuleConfig `json:"hotspot_rules"`
}

// APIRateLimit 接口限流配置
type APIRateLimit struct {
	Resource          string  `json:"resource"`
	Threshold         float64 `json:"threshold"`
	ControlBehavior   int     `json:"control_behavior"`
	MaxQueueingTimeMs uint32  `json:"max_queueing_time_ms"`
	WarmUpPeriodSec   uint32  `json:"warm_up_period_sec"`
	RefResource       string  `json:"ref_resource"`
}

// SystemRuleConfig 系统规则配置
type SystemRuleConfig struct {
	// 是否启用
	Enabled bool `json:"enabled"`

	// CPU使用率阈值
	CpuThreshold float64 `json:"cpu_threshold"`

	// 系统总QPS阈值
	QpsThreshold int64 `json:"qps_threshold"`

	// 平均响应时间阈值（毫秒）
	AvgRtThreshold int64 `json:"avg_rt_threshold"`

	// 并发线程数阈值
	ConcurrencyThreshold int64 `json:"concurrency_threshold"`

	// 系统负载阈值
	LoadThreshold float64 `json:"load_threshold"`
}

// HotspotRuleConfig 热点参数限流配置
type HotspotRuleConfig struct {
	// 资源名称
	Resource string `json:"resource"`

	// 参数索引
	ParamIndex int `json:"param_index"`

	// 阈值
	Threshold int64 `json:"threshold"`

	// 统计窗口大小（秒）
	DurationSec int64 `json:"duration_sec"`

	// 参数例外项
	ParamsMaxCount int `json:"params_max_count"`

	// 特定参数例外
	ParamExemption map[string]int64 `json:"param_exemption"`
}

// SentinelManager Sentinel管理器
type SentinelManager struct {
	config     *RateLimitConfig
	configFile string
	mu         sync.RWMutex
}

var (
	manager     *SentinelManager
	managerOnce sync.Once
)

// InitSentinel 初始化Sentinel
func InitSentinel(configFile string) error {
	var initErr error
	managerOnce.Do(func() {
		manager = &SentinelManager{
			configFile: configFile,
		}

		// 加载配置
		if err := manager.loadConfig(); err != nil {
			log.Printf("[Sentinel] 加载配置失败: %v, 使用默认配置", err)
			manager.config = manager.getDefaultConfig()
		}

		// 初始化Sentinel
		if manager.config.Enabled {
			initErr = manager.initSentinelCore()
			if initErr != nil {
				log.Printf("[Sentinel] 初始化失败: %v", initErr)
				return
			}

			// 加载限流规则
			manager.loadRules()
			log.Println("[Sentinel] 初始化成功")
		} else {
			log.Println("[Sentinel] 限流功能已禁用")
		}
	})

	return initErr
}

// loadConfig 加载配置文件
func (m *SentinelManager) loadConfig() error {
	data, err := os.ReadFile(m.configFile)
	if err != nil {
		return err
	}

	var cfg RateLimitConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}

	m.mu.Lock()
	m.config = &cfg
	m.mu.Unlock()

	return nil
}

// getDefaultConfig 获取默认配置
func (m *SentinelManager) getDefaultConfig() *RateLimitConfig {
	return &RateLimitConfig{
		Enabled:   true,
		GlobalQPS: 10000,
		Apis: []APIRateLimit{
			{
				Resource:          "/goods/add",
				Threshold:         500,
				ControlBehavior:   0,
				MaxQueueingTimeMs: 1000,
			},
			{
				Resource:          "/goods/update",
				Threshold:         800,
				ControlBehavior:   0,
				MaxQueueingTimeMs: 1000,
			},
			{
				Resource:          "/goods/del",
				Threshold:         1000,
				ControlBehavior:   0,
				MaxQueueingTimeMs: 500,
			},
			{
				Resource:          "/goods/id",
				Threshold:         3000,
				ControlBehavior:   0,
				MaxQueueingTimeMs: 500,
			},
			{
				Resource:          "/goods/search",
				Threshold:         500,
				ControlBehavior:   1, // 匀速排队
				MaxQueueingTimeMs: 2000,
			},
		},
		SystemRule: &SystemRuleConfig{
			Enabled:              true,
			CpuThreshold:         0.8,
			QpsThreshold:         5000,
			AvgRtThreshold:       500,
			ConcurrencyThreshold: 1000,
		},
	}
}

// initSentinelCore 初始化Sentinel核心
func (m *SentinelManager) initSentinelCore() error {
	// 创建Sentinel配置
	cfg := config.NewDefaultConfig()
	cfg.Sentinel.Log.Dir = "./logs/sentinel"
	cfg.Sentinel.Log.UsePid = true

	// 初始化Sentinel
	if err := sentinel.InitWithConfig(cfg); err != nil {
		return err
	}

	return nil
}

// loadRules 加载限流规则
func (m *SentinelManager) loadRules() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.config == nil {
		return
	}

	// 加载流控规则
	flowRules := make([]*flow.Rule, 0)

	// 全局限流规则
	if m.config.GlobalQPS > 0 {
		flowRules = append(flowRules, &flow.Rule{
			Resource:               "global",
			TokenCalculateStrategy: flow.Direct,
			ControlBehavior:        flow.Reject,
			Threshold:              m.config.GlobalQPS,
			StatIntervalInMs:       1000,
		})
	}

	// 接口级别限流规则
	for _, api := range m.config.Apis {
		rule := &flow.Rule{
			Resource:               api.Resource,
			TokenCalculateStrategy: flow.Direct,
			Threshold:              api.Threshold,
			StatIntervalInMs:       1000,
		}

		// 设置流控效果
		switch api.ControlBehavior {
		case 0:
			rule.ControlBehavior = flow.Reject
		case 1:
			rule.ControlBehavior = flow.Throttling
			rule.MaxQueueingTimeMs = api.MaxQueueingTimeMs
		}

		// 设置关联资源
		if api.RefResource != "" {
			rule.RelationStrategy = flow.CurrentResource
			rule.RefResource = api.RefResource
		}

		flowRules = append(flowRules, rule)
	}

	// 加载规则
	if len(flowRules) > 0 {
		_, err := flow.LoadRules(flowRules)
		if err != nil {
			log.Printf("[Sentinel] 加载流控规则失败: %v", err)
		} else {
			log.Printf("[Sentinel] 已加载 %d 条流控规则", len(flowRules))
		}
	}

	// 加载系统规则
	if m.config.SystemRule != nil && m.config.SystemRule.Enabled {
		systemRules := make([]*system.Rule, 0)

		if m.config.SystemRule.CpuThreshold > 0 {
			systemRules = append(systemRules, &system.Rule{
				MetricType:   system.CpuUsage,
				TriggerCount: m.config.SystemRule.CpuThreshold,
				Strategy:     system.BBR,
			})
		}

		if m.config.SystemRule.QpsThreshold > 0 {
			systemRules = append(systemRules, &system.Rule{
				MetricType:   system.InboundQPS,
				TriggerCount: float64(m.config.SystemRule.QpsThreshold),
				Strategy:     system.BBR,
			})
		}

		if m.config.SystemRule.AvgRtThreshold > 0 {
			systemRules = append(systemRules, &system.Rule{
				MetricType:   system.AvgRT,
				TriggerCount: float64(m.config.SystemRule.AvgRtThreshold),
				Strategy:     system.BBR,
			})
		}

		if m.config.SystemRule.ConcurrencyThreshold > 0 {
			systemRules = append(systemRules, &system.Rule{
				MetricType:   system.Concurrency,
				TriggerCount: float64(m.config.SystemRule.ConcurrencyThreshold),
				Strategy:     system.BBR,
			})
		}

		if len(systemRules) > 0 {
			_, err := system.LoadRules(systemRules)
			if err != nil {
				log.Printf("[Sentinel] 加载系统规则失败: %v", err)
			} else {
				log.Printf("[Sentinel] 已加载 %d 条系统规则", len(systemRules))
			}
		}
	}

	// 加载热点参数规则
	if len(m.config.HotspotRules) > 0 {
		hotspotRules := make([]*hotspot.Rule, 0)

		for _, hr := range m.config.HotspotRules {
			rule := &hotspot.Rule{
				Resource:      hr.Resource,
				MetricType:    hotspot.QPS,
				ParamIndex:    hr.ParamIndex,
				Threshold:     hr.Threshold,
				DurationInSec: hr.DurationSec,
			}

			hotspotRules = append(hotspotRules, rule)
		}

		_, err := hotspot.LoadRules(hotspotRules)
		if err != nil {
			log.Printf("[Sentinel] 加载热点规则失败: %v", err)
		} else {
			log.Printf("[Sentinel] 已加载 %d 条热点规则", len(hotspotRules))
		}
	}
}

// GetConfig 获取当前配置
func (m *SentinelManager) GetConfig() *RateLimitConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config
}

// GetManager 获取管理器实例
func GetManager() *SentinelManager {
	return manager
}

// ReloadRules 重新加载规则
func ReloadRules() error {
	if manager == nil {
		return nil
	}

	// 重新加载配置文件
	if err := manager.loadConfig(); err != nil {
		return err
	}

	// 重新加载规则
	manager.loadRules()
	return nil
}

// AddFlowRule 动态添加流控规则
func AddFlowRule(resource string, threshold float64, controlBehavior int) error {
	rule := &flow.Rule{
		Resource:               resource,
		TokenCalculateStrategy: flow.Direct,
		Threshold:              threshold,
		StatIntervalInMs:       1000,
	}

	switch controlBehavior {
	case 0:
		rule.ControlBehavior = flow.Reject
	case 1:
		rule.ControlBehavior = flow.Throttling
		rule.MaxQueueingTimeMs = 1000
	}

	_, err := flow.LoadRules([]*flow.Rule{rule})
	return err
}

// RemoveFlowRule 动态移除流控规则
func RemoveFlowRule(resource string) error {
	// 获取现有规则
	rules := flow.GetRules()
	// 过滤掉要删除的规则
	var newRules []*flow.Rule
	for i := range rules {
		if rules[i].Resource != resource {
			newRules = append(newRules, &rules[i])
		}
	}
	_, err := flow.LoadRules(newRules)
	return err
}

// IsEnabled 检查限流是否启用
func IsEnabled() bool {
	if manager == nil || manager.config == nil {
		return false
	}
	return manager.config.Enabled
}

// init 默认初始化（使用默认配置）
func init() {
	// 尝试加载默认配置文件
	configFiles := []string{
		"./config/ratelimit.json",
		"./ratelimit.json",
	}

	for _, file := range configFiles {
		if _, err := os.Stat(file); err == nil {
			if err := InitSentinel(file); err != nil {
				log.Printf("[Sentinel] 默认初始化失败: %v", err)
			}
			return
		}
	}

	// 没有配置文件，使用默认配置
	manager = &SentinelManager{
		config: (&SentinelManager{}).getDefaultConfig(),
	}
	log.Println("[Sentinel] 使用默认配置")
}
