package main

import (
	_ "github.com/yuhang-jieke/opencodeai/srv/api-getaway/basic/inits"
	"github.com/yuhang-jieke/opencodeai/srv/api-getaway/pkg"
	_ "github.com/yuhang-jieke/opencodeai/srv/api-getaway/pkg"
)

func main() {
	factory := pkg.NewSimpleFactory()
	httpService, _ := factory.CreateService(pkg.ServiceTypeHTTP, nil)
	httpService.Start()
}
