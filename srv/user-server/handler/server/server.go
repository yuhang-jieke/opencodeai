package server

import (
	"context"
	"errors"

	__ "github.com/yuhang-jieke/opencodeai/srv/proto"
	"github.com/yuhang-jieke/opencodeai/srv/user-server/basic/config"
	"github.com/yuhang-jieke/opencodeai/srv/user-server/model"
)

type Server struct {
	__.UnimplementedEcommerceServiceServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) AddGoods(_ context.Context, in *__.AddGoodsReq) (*__.AddGoodsResp, error) {
	goods := model.Goods{
		Name:  in.Name,
		Price: in.Price,
		Stock: int(in.Stock),
	}
	err := goods.GoodsAdd(config.DB)
	if err != nil {
		return nil, errors.New("添加失败")
	}
	return &__.AddGoodsResp{
		Message: "添加成功",
	}, nil
}
func (s *Server) UpdateGoods(_ context.Context, in *__.UpdateGoodsReq) (*__.UpdateGoodsResp, error) {
	var goods model.Goods
	err := goods.UpdatePrice(config.DB, in)
	if err != nil {
		return nil, errors.New("修改失败")
	}
	return &__.UpdateGoodsResp{
		Message: "修改成功",
	}, nil
}
func (s *Server) DelGoods(_ context.Context, in *__.DelGoodsReq) (*__.DelGoodsResp, error) {
	var goods model.Goods
	err := goods.GoodsDel(config.DB, in)
	if err != nil {
		return nil, errors.New("删除失败")
	}
	return &__.DelGoodsResp{
		Message: "删除成功",
	}, nil
}
func (s *Server) GetGoodsById(_ context.Context, in *__.GetGoodsByIdReq) (*__.GetGoodsByIdResp, error) {
	var goods model.Goods
	list, err := goods.GoodsId(config.DB, in)
	if err != nil {
		return nil, errors.New("查询失败失败")
	}
	return &__.GetGoodsByIdResp{
		Goods: &__.Goods{
			Id:    int64(list.ID),
			Name:  list.Name,
			Price: list.Price,
			Stock: int64(list.Stock),
		},
	}, nil
}
func (s *Server) SearchGoods(_ context.Context, in *__.SearchGoodsReq) (*__.SearchGoodsResp, error) {
	var goods model.Goods
	var goodslist []model.Goods
	goodslist, err := goods.GoodsSearch(config.DB, in)
	if err != nil {
		return nil, errors.New("搜索失败")
	}
	var list []*__.Goods
	for _, m := range goodslist {
		list = append(list, &__.Goods{
			Id:    int64(m.ID),
			Name:  m.Name,
			Price: m.Price,
			Stock: int64(m.Stock),
		})
	}
	return &__.SearchGoodsResp{
		Goods: list,
	}, nil
}
