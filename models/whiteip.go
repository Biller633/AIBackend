package models

import "aibackend/common/ds"

const WhiteIpTbl = "white_ips"

type WhiteIp struct {
	ModelHead
	Ip string `gorm:"unique_index" json:"ip"`
}

func WhiteIpCreate(pt *WhiteIp) error {
	if err := ds.DB.Table(WhiteIpTbl).Create(pt).Error; err != nil {
		return err
	}
	return nil
}
func WhiteIpExit(ip string) (*WhiteIp, error) {
	var tt []WhiteIp
	ds.DB.Table(WhiteIpTbl).Find(&tt)
	if len(tt) == 0 {
		return nil, nil
	}
	var tmp WhiteIp
	if err := ds.ReadDB.Table(WhiteIpTbl).Where("ip=?", ip).Find(&tmp).Error; err != nil {
		return nil, err
	}
	return &tmp, nil
}

func WhiteIpGet(ip string) (*WhiteIp, error) {
	var tmp WhiteIp
	if err := ds.ReadDB.Table(WhiteIpTbl).Where("ip=?", ip).Find(&tmp).Error; err != nil {
		return nil, err
	}
	return &tmp, nil
}

type WhitIpEditReq struct {
	OldIp string
	NewIp string
}

func WhiteIpEdit(req *WhitIpEditReq) error {
	data := make(map[string]interface{})
	data["ip"] = req.NewIp
	var tmp WhiteIp
	if err := ds.DB.Table(WhiteIpTbl).Where("ip = ?", req.OldIp).Find(&tmp).Error; err != nil {
		return err
	}
	if err := ds.DB.Table(WhiteIpTbl).Where("ip = ?", req.OldIp).Update(data).Error; err != nil {
		return err
	}
	return nil
}
func WhiteIpByIp(ip string) error {
	var data WhiteIp
	if err := ds.DB.Table(WhiteIpTbl).Where("ip = ?", ip).Find(&data).Error; err != nil {
		return err
	}
	return nil
}
func WhiteIpDelIp(ip string) error {
	var data WhiteIp
	if err := ds.DB.Table(WhiteIpTbl).Where("ip = ?", ip).Find(&data).Error; err != nil {
		return err
	}
	ds.DB.Delete(&data)
	return nil
}

func WhiteIpDel(id int64) error {
	var data WhiteIp
	if err := ds.DB.Table(WhiteIpTbl).Where("id = ?", id).Find(&data).Error; err != nil {
		return err
	}
	ds.DB.Delete(&data)
	return nil
}
func WhiteIpList(query *PageQuery) ([]WhiteIp, int, error) {
	offset, limit, err := query.GetOffset()
	if err != nil {
		return nil, 0, err
	}
	db := ds.ReadDB
	count := 0
	var list []WhiteIp
	if err := db.Table(WhiteIpTbl).Count(&count).Offset(offset).Limit(limit).Order("id desc").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, count, nil
}
func WhiteIps() ([]WhiteIp, error) {
	db := ds.ReadDB
	var list []WhiteIp
	if err := db.Table(WhiteIpTbl).Order("id desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
