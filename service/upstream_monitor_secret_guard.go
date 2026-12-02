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
package service

import (
	"fmt"
	"strings"

	"github.com/uter-ai/uter/common"
)

// 监测模块的密钥来源守卫（2026-12-02 用户红线）：
//   - 管理-监测只允许调用用户配置的 API 密钥，不允许代码自己生成密钥调用；
//   - WorkBuddy / 任何 AI 不得自行生成密钥，密钥只能用户手动生成。
//
// 因此本模块的所有密钥必须来自两个配置源之一，且只能经本文件的校验入口：
//   1. 渠道/监测任务里用户配置的密钥（api_key_encrypted，运行时解密）；
//   2. 系统设置里按渠道配置的探针令牌（billing_probe_token.<channelId>，运行时解密）。
//      全局探针令牌已删除：运行时严格使用被监测渠道自己的令牌，缺失即
//      fail-closed，不回退、不串用其它渠道的令牌。
//
// 唯一允许的「字符串构造」是用户已明确授权的渠道 pin 派生
// sk-<配置的key>-<channelId>，它必须基于配置解密出的密钥，不得凭空生成。
// 任何空值、掩码、占位符或未通过校验的值一律 fail-closed，绝不发起请求。

// ErrMonitorSecretNotConfigured 表示密钥不是用户配置的可用明文。
var ErrMonitorSecretNotConfigured = fmt.Errorf("monitor secret is not an operator-configured key")

// configuredMonitorSecret 校验一个来自配置解密的密钥是否可用于发起监测请求。
// 它不生成任何密钥，只做来源形态校验：
//   - 空串 / 纯空白：未配置；
//   - 掩码串（前端回显形态）：不是真实密钥；
//   - 明显占位符（test/demo/placeholder/dummy/你的key 等）：不是用户手动生成的密钥。
//
// 注意：这里刻意不做「白名单前缀」校验，因为用户可能配置非 sk- 形式的渠道密钥。
func configuredMonitorSecret(value, purpose string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("%s: %w: empty", purpose, ErrMonitorSecretNotConfigured)
	}
	if common.IsMaskedSecret(trimmed) {
		return "", fmt.Errorf("%s: %w: masked value is not a real key", purpose, ErrMonitorSecretNotConfigured)
	}
	lower := strings.ToLower(trimmed)
	for _, marker := range []string{
		"placeholder", "your-key", "your_api_key", "changeme",
		"dummy", "test-key", "demo-key", "xxxx",
	} {
		if strings.Contains(lower, marker) {
			return "", fmt.Errorf("%s: %w: looks like a placeholder", purpose, ErrMonitorSecretNotConfigured)
		}
	}
	return trimmed, nil
}
