package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/opencodeai/srv/api-getaway/basic/config"
	__ "github.com/yuhang-jieke/opencodeai/srv/proto"
)

func GoodsAdd(c *gin.Context) {
	var form __.AddGoodsReq
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	_, err := config.GoodsClient.AddGoods(c, &__.AddGoodsReq{
		Name:  form.Name,
		Price: form.Price,
		Stock: form.Stock,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "添加失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "添加成功",
	})
	return
}
func GoodsUpdate(c *gin.Context) {
	var form __.UpdateGoodsReq
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	_, err := config.GoodsClient.UpdateGoods(c, &__.UpdateGoodsReq{
		Id:    form.Id,
		Price: form.Price,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "修改失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "修改成功",
	})
	return
}
func GoodsDel(c *gin.Context) {
	var form __.DelGoodsReq
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	_, err := config.GoodsClient.DelGoods(c, &__.DelGoodsReq{
		Id: form.Id,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "删除失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "删除成功",
	})
	return
}
func GoodsId(c *gin.Context) {
	var form __.GetGoodsByIdReq
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	r, err := config.GoodsClient.GetGoodsById(c, &__.GetGoodsByIdReq{
		Id: form.Id,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "搜索失败" + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "搜索成功",
		"data": r,
	})
	return
}
func GoodsSearch(c *gin.Context) {
	var form __.SearchGoodsReq
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	r, err := config.GoodsClient.SearchGoods(c, &__.SearchGoodsReq{
		Page:     form.Page,
		Size:     form.Size,
		Id:       form.Id,
		Name:     form.Name,
		MaxPrice: form.MaxPrice,
		MinProto: form.MinProto,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "搜索失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "搜索成功",
		"data": r,
	})
	return
}
