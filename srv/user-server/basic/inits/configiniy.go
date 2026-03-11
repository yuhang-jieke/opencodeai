package inits

import (
	"github.com/spf13/viper"
	"github.com/yuhang-jieke/opencodeai/srv/user-server/basic/config"
)

func ConfigInit() {
	viper.SetConfigFile("C:\\Users\\ZhuanZ\\Desktop\\zuoye310\\opencodeai\\config.yaml")
	viper.ReadInConfig()
	viper.Unmarshal(&config.GlobalConf)
}
