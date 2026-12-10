/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package operation_setting

import (
	"slices"
	"strings"

	"github.com/uter-ai/uter/common"
	"github.com/uter-ai/uter/setting/config"
)

const (
	ModelSquareSortManual = "manual"
	ModelSquareSortUsage  = "usage"
	ModelSquareSortMixed  = "mixed"

	ModelSquareMetricRequests = "requests"
	ModelSquareMetricTokens   = "tokens"
)

// ModelSquareSetting holds the Recommended order of the model square.
type ModelSquareSetting struct {
	SortMode   string   `json:"sort_mode"`   // manual, usage or mixed
	SortMetric string   `json:"sort_metric"` // usage metric: requests or tokens
	SortDays   int      `json:"sort_days"`   // usage period in days: 1, 7 or 30
	SortModels []string `json:"sort_models"` // manual order, or the pinned models in mixed mode
}

// An empty manual list keeps the model square in name order.
var modelSquareSetting = ModelSquareSetting{
	SortMode:   ModelSquareSortManual,
	SortMetric: ModelSquareMetricTokens,
	SortDays:   7,
	SortModels: []string{},
}

func init() {
	config.GlobalConfig.Register("model_square_setting", &modelSquareSetting)
}

func GetModelSquareSetting() *ModelSquareSetting {
	return &modelSquareSetting
}

// ValidateModelSquareOption rejects model square order values the square cannot use.
func ValidateModelSquareOption(key, value string) error {
	settingName, ok := strings.CutPrefix(key, "model_square_setting.")
	if !ok {
		return nil
	}
	valid := false
	switch settingName {
	case "sort_mode":
		valid = slices.Contains([]string{ModelSquareSortManual, ModelSquareSortUsage, ModelSquareSortMixed}, value)
	case "sort_metric":
		valid = value == ModelSquareMetricRequests || value == ModelSquareMetricTokens
	case "sort_days":
		valid = slices.Contains([]string{"1", "7", "30"}, value)
	case "sort_models":
		var names []string
		valid = common.UnmarshalJsonStr(value, &names) == nil
	}
	if !valid {
		return common.NewMessage("Invalid model square order setting")
	}
	return nil
}
