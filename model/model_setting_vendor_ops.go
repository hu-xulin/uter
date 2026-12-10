package model

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/uter-ai/uter/common"

	"gorm.io/gorm"
)

// ModelSettingVendorMergeRule 是模型设置页专用的合并规则表，与 vendors 页的
// vendor_merge_rules 物理隔离，保证两页的合并决策互不影响。
type ModelSettingVendorMergeRule struct {
	Id             int            `json:"id"`
	SourceName     string         `json:"source_name" gorm:"size:128;not null"`
	SourceKey      string         `json:"-" gorm:"size:128;not null;uniqueIndex:uk_msvmrule_source_delete_at,priority:1"`
	SourcePatterns string         `json:"source_patterns" gorm:"type:text"`
	TargetVendorID int            `json:"target_vendor_id" gorm:"not null"`
	CreatedTime    int64          `json:"created_time"`
	UpdatedTime    int64          `json:"updated_time"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index;uniqueIndex:uk_msvmrule_source_delete_at,priority:2"`
}

func (ModelSettingVendorMergeRule) TableName() string { return "model_setting_vendor_merge_rules" }

func ListModelSettingVendorMergeRules() ([]*ModelSettingVendorMergeRule, error) {
	var rules []*ModelSettingVendorMergeRule
	if err := DB.Order("id DESC").Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}

func DeleteModelSettingVendorMergeRule(id int) error {
	return DB.Delete(&ModelSettingVendorMergeRule{}, id).Error
}

func recordModelSettingVendorMergeRule(tx *gorm.DB, sourceName string, patterns []string, targetVendorID int) error {
	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" || targetVendorID <= 0 {
		return nil
	}
	var exists int64
	if err := tx.Model(&ModelSettingVendor{}).Where("id = ?", targetVendorID).Count(&exists).Error; err != nil {
		return err
	}
	if exists == 0 {
		return nil
	}
	key := VendorMergeKey(sourceName)
	var active ModelSettingVendorMergeRule
	if err := tx.Where("source_key = ?", key).First(&active).Error; err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	now := common.GetTimestamp()
	return tx.Create(&ModelSettingVendorMergeRule{
		SourceName: sourceName, SourceKey: key,
		SourcePatterns: EncodeVendorMergePatterns(patterns),
		TargetVendorID: targetVendorID, CreatedTime: now, UpdatedTime: now,
	}).Error
}

// buildModelSettingVendorOperationPreview 在 model_settings 表上计算操作预览，
// 供应商来源来自 model_setting_vendors；语义与管理页一致，但表完全隔离。
func buildModelSettingVendorOperationPreview(db *gorm.DB, operation VendorOperation) (*VendorOperationPreview, error) {
	if operation.Action != "assign" && operation.Action != "merge" && operation.Action != "delete" {
		return nil, errors.New("unsupported vendor operation")
	}
	ids := append([]int{}, operation.VendorIDs...)
	if operation.Action == "assign" {
		ids = append([]int{}, operation.ModelIDs...)
	}
	if len(ids) == 0 || len(ids) > 1000 {
		return nil, errors.New("select between 1 and 1000 records")
	}
	slices.Sort(ids)
	for i, id := range ids {
		if id <= 0 || i > 0 && ids[i-1] == id {
			return nil, errors.New("invalid or duplicate selection")
		}
	}
	preview := &VendorOperationPreview{Action: operation.Action, Sources: []Vendor{}, Models: []VendorAssignmentModel{}}
	var vendors []ModelSettingVendor
	if err := db.Session(&gorm.Session{}).Order("id").Find(&vendors).Error; err != nil {
		return nil, err
	}
	byID := make(map[int]*ModelSettingVendor, len(vendors))
	for i := range vendors {
		byID[vendors[i].Id] = &vendors[i]
	}
	if operation.Action != "delete" {
		if operation.TargetVendorID <= 0 {
			return nil, errors.New("select a saved target vendor")
		}
		if byID[operation.TargetVendorID] == nil {
			return nil, fmt.Errorf("%w: target vendor does not exist", ErrVendorConflict)
		}
		preview.Target = &Vendor{Id: byID[operation.TargetVendorID].Id, Name: byID[operation.TargetVendorID].Name}
	}
	var models []ModelSetting
	query := db.Session(&gorm.Session{}).Model(&ModelSetting{}).Order("id")
	if operation.Action == "assign" {
		query = query.Where("id IN ?", ids)
	} else {
		for _, id := range ids {
			vendor := byID[id]
			if vendor == nil {
				return nil, fmt.Errorf("%w: source vendor does not exist", ErrVendorConflict)
			}
			if operation.Action == "merge" && id == operation.TargetVendorID {
				return nil, errors.New("target vendor cannot also be a source")
			}
			preview.Sources = append(preview.Sources, Vendor{Id: vendor.Id, Name: vendor.Name})
		}
		query = query.Where("vendor_id IN ?", ids)
	}
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}
	if operation.Action == "assign" && len(models) != len(ids) {
		return nil, fmt.Errorf("%w: a selected model no longer exists", ErrVendorConflict)
	}
	counts := make(map[int]int64)
	for _, item := range models {
		row := VendorAssignmentModel{ID: item.Id, ModelName: item.ModelName, NameRule: item.NameRule, VendorID: item.VendorID, UpdatedTime: item.UpdatedTime}
		if vendor, ok := byID[item.VendorID]; ok {
			row.VendorName = vendor.Name
		}
		if operation.Action == "assign" {
			if vendor, ok := byID[item.VendorID]; ok && !slices.ContainsFunc(preview.Sources, func(v Vendor) bool { return v.Id == vendor.Id }) {
				preview.Sources = append(preview.Sources, Vendor{Id: vendor.Id, Name: vendor.Name})
			}
		}
		preview.Models = append(preview.Models, row)
		counts[item.VendorID]++
	}
	if operation.Action == "delete" && len(models) > 0 {
		return nil, &VendorReferenceError{Counts: counts}
	}
	slices.SortFunc(preview.Sources, func(a, b Vendor) int { return a.Id - b.Id })
	modelVersions := make([]string, 0, len(models))
	for i := range models {
		encoded, _ := common.Marshal([]any{models[i].Id, models[i].UpdatedTime})
		modelVersions = append(modelVersions, fmt.Sprintf("%x", sha256.Sum256(encoded)))
	}
	encoded, err := common.Marshal([]any{preview, modelVersions})
	if err != nil {
		return nil, err
	}
	preview.Version = fmt.Sprintf("%x", sha256.Sum256(encoded))
	return preview, nil
}

func PreviewModelSettingVendorOperation(operation VendorOperation) (*VendorOperationPreview, error) {
	return buildModelSettingVendorOperationPreview(DB, operation)
}

func ApplyModelSettingVendorOperation(operation VendorOperation) (*VendorOperationResult, error) {
	if operation.ExpectedVersion == "" {
		return nil, ErrVendorConflict
	}
	result := &VendorOperationResult{UpdatedModels: []int{}, DeletedVendors: []int{}}
	err := metadataTransaction(func(tx *gorm.DB) error {
		preview, err := buildModelSettingVendorOperationPreview(lockForUpdate(tx), operation)
		if err != nil {
			return err
		}
		if preview.Version != operation.ExpectedVersion {
			return ErrVendorConflict
		}
		for _, item := range preview.Models {
			if item.VendorID != operation.TargetVendorID {
				result.UpdatedModels = append(result.UpdatedModels, item.ID)
			}
		}
		if len(result.UpdatedModels) > 0 {
			if err := tx.Model(&ModelSetting{}).Where("id IN ?", result.UpdatedModels).
				Updates(map[string]any{"vendor_id": operation.TargetVendorID, "updated_time": common.GetTimestamp()}).Error; err != nil {
				return err
			}
		}
		if operation.Action == "merge" || operation.Action == "delete" {
			realDeleted := make([]int, 0)
			for _, vendor := range preview.Sources {
				if vendor.Id > 0 {
					realDeleted = append(realDeleted, vendor.Id)
				}
			}
			if operation.Action == "merge" {
				for _, vendor := range preview.Sources {
					if err := recordModelSettingVendorMergeRule(tx, vendor.Name, defaultBrandPatterns(vendor.Name), operation.TargetVendorID); err != nil {
						return err
					}
				}
			}
			if len(realDeleted) > 0 {
				if err := tx.Where("id IN ?", realDeleted).Delete(&ModelSettingVendor{}).Error; err != nil {
					return err
				}
				result.DeletedVendors = realDeleted
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
