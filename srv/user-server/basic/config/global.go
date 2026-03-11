package config

import (
	"github.com/yuhang-jieke/opencodeai/registry"
	"gorm.io/gorm"
)

var (
	GlobalConf   *AppConfig
	DB           *gorm.DB
	ConsulClient *registry.Client
	RuntimePort  int // 运行时端口（由命令行参数指定）
)
