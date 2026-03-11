package model

import (
	__ "github.com/yuhang-jieke/opencodeai/srv/proto"
	"gorm.io/gorm"
)

type Goods struct {
	gorm.Model
	Name  string  `gorm:"type:varchar(30);comment:商品名称"`
	Price float64 `gorm:"type:decimal(10,2);comment:商品价格"`
	Stock int     `gorm:"type:int(11);comment:商品库存"`
}

func (g *Goods) GoodsAdd(db *gorm.DB) error {
	return db.Create(&g).Error
}

func (g *Goods) UpdatePrice(db *gorm.DB, in *__.UpdateGoodsReq) error {
	return db.Model(&Goods{}).Where("id=?", in.Id).Update("price", in.Price).Error
}

func (g *Goods) GoodsDel(db *gorm.DB, in *__.DelGoodsReq) interface{} {
	return db.Model(&Goods{}).Where("id=?", in.Id).Delete(&g).Error
}

func (g *Goods) GoodsId(db *gorm.DB, in *__.GetGoodsByIdReq) (Goods, error) {
	var list Goods
	err := db.Model(&Goods{}).Where("id=?", in.Id).First(&list).Error
	return list, err

}

func (g *Goods) GoodsSearch(db *gorm.DB, in *__.SearchGoodsReq) ([]Goods, error) {
	var list []Goods
	if in.Page < 0 || in.Page > 3 {
		in.Page = 1
	}
	if in.Size < 0 || in.Page > 3 {
		in.Size = 1
	}
	tx := db.Model(Goods{})
	if in.Name != "" {
		tx = tx.Where("name like ?", "%"+in.Name+"%")
	}
	if in.MaxPrice > 0 && in.MinProto > 0 && in.MaxPrice > in.MinProto {
		tx = tx.Model(&Goods{}).Where("price between ? and ?", in.MinProto, in.MaxPrice)
	}
	if in.Id > 0 {
		tx = tx.Where("id=?", in.Id)
	}
	Offset := (in.Page - 1) * in.Size
	err := tx.Offset(int(Offset)).Limit(int(in.Size)).Find(&list).Error
	return list, err
}
