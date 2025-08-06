package models

import "aibackend/common/ds"

const BlackIpTbl = "black_ips"

type BlackIp struct {
	ModelHead
	Ip string `gorm:"unique_index" json:"ip"`
}

func BlackIpCreate(pt *BlackIp) error {
	if err := ds.DB.Table(BlackIpTbl).Create(pt).Error; err != nil {
		return err
	}
	return nil
}

func BlackIpGet(ip string) (*BlackIp, error) {
	var tmp BlackIp
	if err := ds.ReadDB.Table(BlackIpTbl).Where("ip=?", ip).Find(&tmp).Error; err != nil {
		return nil, err
	}
	return &tmp, nil
}

func BlackIpDel(id int64) error {
	var data BlackIp
	if err := ds.DB.Table(BlackIpTbl).Where("id = ?", id).Find(&data).Error; err != nil {
		return err
	}
	ds.DB.Delete(&data)
	return nil
}
func BlackIpList(query *PageQuery) ([]BlackIp, int, error) {
	offset, limit, err := query.GetOffset()
	if err != nil {
		return nil, 0, err
	}
	db := ds.ReadDB
	count := 0
	var list []BlackIp
	if err := db.Table(BlackIpTbl).Count(&count).Offset(offset).Limit(limit).Order("id desc").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, count, nil
}
