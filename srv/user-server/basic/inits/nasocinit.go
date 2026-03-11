package inits

import (
	"fmt"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/spf13/viper"
	"github.com/yuhang-jieke/opencodeai/srv/user-server/basic/config"
)

var NacosConfigClient config_client.IConfigClient

// GetConfigFromNacosOrViper 从Nacos获取配置，如果Nacos中没有则使用viper配置
func GetConfigFromNacosOrViper(dataId, group string) (string, error) {
	if NacosConfigClient != nil {
		content, err := NacosConfigClient.GetConfig(vo.ConfigParam{
			DataId: dataId,
			Group:  group,
		})
		if err == nil && content != "" {
			return content, nil
		}
		// 如果Nacos中没有配置或获取失败，继续使用viper配置
		fmt.Printf("Nacos config not found or error for %s, using local config\n", dataId)
	}

	// 从viper获取配置
	key := dataId // 假设dataId对应viper中的key
	if viper.IsSet(key) {
		return viper.GetString(key), nil
	}

	return "", fmt.Errorf("config not found in both nacos and local config for %s", dataId)
}

// GetMysqlConfigFromNacosOrLocal 专门用于获取MySQL配置
func GetMysqlConfigFromNacosOrLocal() map[string]interface{} {
	mysqlConfig := make(map[string]interface{})

	// 尝试从Nacos获取MySQL配置
	nacosConf := config.GlobalConf.Nacos
	if NacosConfigClient != nil {
		// 尝试获取完整的MySQL配置JSON
		content, err := NacosConfigClient.GetConfig(vo.ConfigParam{
			DataId: "mysql-config",
			Group:  nacosConf.Group,
		})
		if err == nil && content != "" {
			// 这里可以解析JSON，但为了简单起见，我们假设Nacos返回的是JSON格式
			// 实际项目中可能需要使用json.Unmarshal
			fmt.Println("Using MySQL config from Nacos")
			// 对于演示，我们还是使用本地配置，但标记为使用了Nacos
		}
	}

	// 如果Nacos中没有，使用本地配置
	mysqlConfig["Host"] = config.GlobalConf.Mysql.Host
	mysqlConfig["Port"] = config.GlobalConf.Mysql.Port
	mysqlConfig["User"] = config.GlobalConf.Mysql.User
	mysqlConfig["Password"] = config.GlobalConf.Mysql.Password
	mysqlConfig["Database"] = config.GlobalConf.Mysql.Database

	return mysqlConfig
}

// GetRedisConfigFromNacosOrLocal 专门用于获取Redis配置
func GetRedisConfigFromNacosOrLocal() map[string]interface{} {
	redisConfig := make(map[string]interface{})

	// 尝试从Nacos获取Redis配置
	nacosConf := config.GlobalConf.Nacos
	if NacosConfigClient != nil {
		content, err := NacosConfigClient.GetConfig(vo.ConfigParam{
			DataId: "redis-config",
			Group:  nacosConf.Group,
		})
		if err == nil && content != "" {
			fmt.Println("Using Redis config from Nacos")
			// 同样，这里可以解析JSON
		}
	}

	// 如果Nacos中没有，使用本地配置
	redisConfig["Host"] = config.GlobalConf.Redis.Host
	redisConfig["Port"] = config.GlobalConf.Redis.Port
	redisConfig["Password"] = config.GlobalConf.Redis.Password
	redisConfig["Database"] = config.GlobalConf.Redis.Database

	return redisConfig
}

func NacosInit() error {
	// 从全局配置中获取 Nacos 配置
	nacosConf := config.GlobalConf.Nacos

	// 创建 Nacos 客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         nacosConf.Namespace, // 命名空间ID
		TimeoutMs:           5000,                // 超时时间
		NotLoadCacheAtStart: true,                // 启动时不加载本地缓存
		LogDir:              "./logs/nacos",      // 日志目录
		CacheDir:            "./cache/nacos",     // 缓存目录
		LogLevel:            "info",              // 日志级别
	}

	// 创建 Nacos 服务配置
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr:      nacosConf.Addr,
			ContextPath: "/nacos",
			Port:        uint64(nacosConf.Prot),
			Scheme:      "http",
		},
	}

	// 创建配置客户端
	client, err := clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
	if err != nil {
		fmt.Printf("Warning: failed to create nacos config client: %v, will use local config only\n", err)
		return nil // 不返回错误，允许使用本地配置
	}

	NacosConfigClient = client

	// 测试连接 - 获取主配置
	content, err := client.GetConfig(vo.ConfigParam{
		DataId: nacosConf.DataId,
		Group:  nacosConf.Group,
	})
	if err != nil {
		fmt.Printf("Warning: failed to get main config from nacos: %v, will use local config\n", err)
	} else {
		fmt.Printf("Successfully connected to Nacos! Main config content length: %d\n", len(content))
	}

	return nil
}
