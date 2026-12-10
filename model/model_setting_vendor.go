package model

import (
	"errors"
	"sort"
	"strings"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

// ModelSettingVendor 是模型管理-模型设置页专用的供应商表。
//
// 它与管理-模型页使用的 Vendor/vendors 表物理隔离：两页各自增删改互不影响。
// 字段与 Vendor 保持一致，使前端 Vendor 类型与现有i18n/图标逻辑无需改动；
// model_count/version 同样是 gorm:"-" 的展示字段。
type ModelSettingVendor struct {
	ModelCount  int64          `json:"model_count" gorm:"-"`
	Version     string         `json:"version,omitempty" gorm:"-"`
	Id          int            `json:"id"`
	Name        string         `json:"name" gorm:"size:128;not null;uniqueIndex:uk_ms_vendor_name_delete_at,priority:1"`
	Description string         `json:"description,omitempty" gorm:"type:text"`
	Icon        string         `json:"icon,omitempty" gorm:"type:varchar(128)"`
	Status      int            `json:"status" gorm:"default:1"`
	CreatedTime int64          `json:"created_time" gorm:"bigint"`
	UpdatedTime int64          `json:"updated_time" gorm:"bigint"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index;uniqueIndex:uk_ms_vendor_name_delete_at,priority:2"`
}

func (ModelSettingVendor) TableName() string { return "model_setting_vendors" }

// SeedModelSettingVendors 在模型设置厂商表为空时，从 vendors 复制一份初始数据。
// 只在空表时执行，保证运营后续在两页各自维护的数据不会被再次覆盖。
func SeedModelSettingVendors() error {
	var count int64
	if err := DB.Model(&ModelSettingVendor{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	var source []Vendor
	if err := DB.Order("id").Find(&source).Error; err != nil {
		return err
	}
	if len(source) == 0 {
		return nil
	}
	rows := make([]ModelSettingVendor, 0, len(source))
	for _, v := range source {
		rows = append(rows, ModelSettingVendor{
			Id: v.Id, Name: v.Name, Description: v.Description, Icon: v.Icon,
			Status: v.Status, CreatedTime: v.CreatedTime, UpdatedTime: v.UpdatedTime,
		})
	}
	return DB.Create(&rows).Error
}

func modelSettingVendorVersion(v *ModelSettingVendor) string {
	return VendorRecordVersion(&Vendor{
		Id: v.Id, Name: v.Name, Description: v.Description, Icon: v.Icon,
		Status: v.Status, CreatedTime: v.CreatedTime, UpdatedTime: v.UpdatedTime,
	})
}

// MirrorSyncedVendorsToModelSetting 把共享同步链路新建的供应商镜像到模型设置
// 厂商表（保留原 ID，使归属关系一致）。只补充新表缺失的记录，不覆盖运营在
// 模型设置页对已有厂商的编辑，从而保证"同步也写新表"且两页数据各自独立。
func MirrorSyncedVendorsToModelSetting() error {
	var source []Vendor
	if err := DB.Order("id").Find(&source).Error; err != nil {
		return err
	}
	var existing []ModelSettingVendor
	if err := DB.Select("id", "name").Find(&existing).Error; err != nil {
		return err
	}
	seenID := make(map[int]bool, len(existing))
	seenName := make(map[string]bool, len(existing))
	for _, v := range existing {
		seenID[v.Id] = true
		seenName[strings.ToLower(strings.TrimSpace(v.Name))] = true
	}
	for _, v := range source {
		key := strings.ToLower(strings.TrimSpace(v.Name))
		if seenID[v.Id] || seenName[key] {
			continue
		}
		row := ModelSettingVendor{
			Id: v.Id, Name: v.Name, Description: v.Description, Icon: v.Icon,
			Status: v.Status, CreatedTime: v.CreatedTime, UpdatedTime: v.UpdatedTime,
		}
		if err := DB.Create(&row).Error; err != nil {
			return err
		}
		seenID[row.Id] = true
		seenName[key] = true
	}
	return nil
}

// SearchModelSettingVendors 列模型设置厂商表；关联模型数取 model_settings.vendor_id。
// 与厂商标签一致支持 keyword/association 过滤、按关联模型数降序、内存分页。
func SearchModelSettingVendors(keyword, association string, offset, limit int) ([]*ModelSettingVendor, int64, error) {
	db := DB.Model(&ModelSettingVendor{})
	if keyword != "" {
		like, err := likeContains(keyword)
		if err != nil {
			return nil, 0, err
		}
		db = db.Where("name LIKE ? ESCAPE '!' OR description LIKE ? ESCAPE '!'", like, like)
	}
	var vendors []*ModelSettingVendor
	if err := db.Order("id DESC").Find(&vendors).Error; err != nil {
		return nil, 0, err
	}
	counts, err := getModelSettingVendorModelCounts()
	if err != nil {
		return nil, 0, err
	}
	if association == "linked" || association == "unlinked" {
		filtered := vendors[:0]
		for _, v := range vendors {
			linked := counts[v.Id] > 0
			if linked == (association == "linked") {
				filtered = append(filtered, v)
			}
		}
		vendors = filtered
	}
	sortModelSettingVendors(vendors, counts)
	total := int64(len(vendors))
	end := offset + limit
	if end > len(vendors) {
		end = len(vendors)
	}
	page := vendors[offset:end]
	for _, v := range page {
		v.ModelCount = counts[v.Id]
		v.Version = modelSettingVendorVersion(v)
	}
	return page, total, nil
}

func sortModelSettingVendors(vendors []*ModelSettingVendor, counts map[int]int64) {
	sort.SliceStable(vendors, func(i, j int) bool {
		if counts[vendors[i].Id] != counts[vendors[j].Id] {
			return counts[vendors[i].Id] > counts[vendors[j].Id]
		}
		return strings.ToLower(vendors[i].Name) < strings.ToLower(vendors[j].Name)
	})
}

// GetModelSettingVendorModelCounts 供模型配置列表返回 vendor_counts，
// 统计口径与厂商标签完全一致：只数 model_settings.vendor_id。
func GetModelSettingVendorModelCounts() (map[int]int64, error) {
	return getModelSettingVendorModelCounts()
}

func getModelSettingVendorModelCounts() (map[int]int64, error) {
	var rows []struct {
		VendorID int   `gorm:"column:vendor_id"`
		Count    int64 `gorm:"column:cnt"`
	}
	if err := DB.Model(&ModelSetting{}).
		Select("vendor_id", "count(*) as cnt").
		Where("vendor_id > 0").
		Group("vendor_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[int]int64, len(rows))
	for _, row := range rows {
		counts[row.VendorID] = row.Count
	}
	return counts, nil
}

func GetModelSettingVendorByID(id int) (*ModelSettingVendor, error) {
	if id <= 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var v ModelSettingVendor
	if err := DB.First(&v, id).Error; err != nil {
		return nil, err
	}
	counts, err := getModelSettingVendorModelCounts()
	if err != nil {
		return nil, err
	}
	v.ModelCount = counts[v.Id]
	v.Version = modelSettingVendorVersion(&v)
	return &v, nil
}

func (v *ModelSettingVendor) Insert() error {
	v.Id = 0
	return metadataTransaction(func(tx *gorm.DB) error {
		if err := validateModelSettingVendorMetadata(tx, v); err != nil {
			return err
		}
		now := common.GetTimestamp()
		v.CreatedTime, v.UpdatedTime, v.Status = now, now, 1
		return tx.Create(v).Error
	})
}

func (v *ModelSettingVendor) Update() error {
	if v.Id <= 0 {
		return errors.New("invalid vendor id")
	}
	return metadataTransaction(func(tx *gorm.DB) error {
		var saved ModelSettingVendor
		if err := tx.First(&saved, v.Id).Error; err != nil {
			return err
		}
		if v.Version != "" && v.Version != modelSettingVendorVersion(&saved) {
			return ErrVendorConflict
		}
		if err := validateModelSettingVendorMetadata(tx, v); err != nil {
			return err
		}
		v.CreatedTime, v.Status, v.UpdatedTime = saved.CreatedTime, saved.Status, common.GetTimestamp()
		return tx.Model(&ModelSettingVendor{}).Where("id = ?", v.Id).Updates(map[string]any{
			"name": v.Name, "description": v.Description, "icon": v.Icon, "updated_time": v.UpdatedTime,
		}).Error
	})
}

func validateModelSettingVendorMetadata(tx *gorm.DB, vendor *ModelSettingVendor) error {
	vendor.Name = strings.TrimSpace(vendor.Name)
	vendor.Icon = strings.TrimSpace(vendor.Icon)
	if vendor.Name == "" {
		return errors.New("vendor name is required")
	}
	var others []ModelSettingVendor
	if err := tx.Select("id", "name").Where("id <> ?", vendor.Id).Find(&others).Error; err != nil {
		return err
	}
	for _, other := range others {
		if strings.EqualFold(strings.TrimSpace(other.Name), vendor.Name) {
			return errors.New("vendor name already exists")
		}
	}
	return nil
}

// DeleteModelSettingVendors 拒绝删除仍被 model_settings 引用的供应商。
func DeleteModelSettingVendors(ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	counts, err := getModelSettingVendorModelCounts()
	if err != nil {
		return err
	}
	refs := make(map[int]int64)
	for _, id := range ids {
		if counts[id] > 0 {
			refs[id] = counts[id]
		}
	}
	if len(refs) > 0 {
		return &VendorReferenceError{Counts: refs}
	}
	return DB.Where("id IN ?", ids).Delete(&ModelSettingVendor{}).Error
}
