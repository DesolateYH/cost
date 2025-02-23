package mysql

import (
	"cost/model"
	"github.com/DesolateYH/libary-yh-go/myerrors"
)

func CreateItem(Items []*model.Item) error {
	return GetClient().Create(Items).Error
}

func DeleteItem(ItemId int64) error {
	return GetClient().Where("id = ?", ItemId).Delete(&model.Item{}).Error
}

func UpdateItem(Item *model.Item) error {
	return GetClient().Updates(Item).Error
}

func GetItem(id int32) (*model.Item, error) {
	res := &model.Item{}
	if err := GetClient().First(res, id).Error; err != nil {
		return nil, myerrors.WrapError(err, myerrors.Field("id", id))
	}
	return res, nil
}
