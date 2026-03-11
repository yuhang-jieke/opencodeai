package inits

import (
	"fmt"

	"github.com/yuhang-jieke/opencodeai/srv/user-server/basic/config"
	"github.com/yuhang-jieke/opencodeai/srv/user-server/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func MysqlInit() {
	var err error
	// 获取MySQL配置（Nacos优先，本地配置备选）
	mysqlConfig := GetMysqlConfigFromNacosOrLocal()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		mysqlConfig["User"], mysqlConfig["Password"], mysqlConfig["Host"], mysqlConfig["Port"], mysqlConfig["Database"])
	config.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败")
	}
	fmt.Println("数据库连接成功")
	err = config.DB.AutoMigrate(&model.Goods{})
	if err != nil {
		panic("数据表迁移失败")
	}
	fmt.Println("数据表迁移成功")
}
