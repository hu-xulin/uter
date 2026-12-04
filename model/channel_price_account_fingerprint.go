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
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
)

// 第 13.2 节：渠道采购价格必须绑定上游账号身份。
//
// 账号指纹由「渠道 ID + 渠道类型 + 稳定账号 ID」生成，满足三个约束：
//  1. 稳定：同一账号重复生成结果一致，凭证轮换但不换账号时指纹不变；
//  2. 不可逆：SHA-256 单向，不泄露原始账号标识；
//  3. 非敏感：调用方只能传稳定账号 ID，禁止传 API Key / Bearer / Cookie。
//
// 不同渠道、不同账号必须得到不同指纹；账号凭证轮换但账号未变时指纹必须
// 保持稳定（由调用方传入同一个 stableAccountID 实现）。
var (
	ErrInvalidChannelID          = errors.New("invalid channel ID")
	ErrProviderRequired          = errors.New("provider is required")
	ErrAccountIdentityRequired   = errors.New("stable account identity is required")
	ErrCredentialUsedAsAccountID = errors.New("credential-like value is not a stable account identity")
)

// credentialLikePrefixes 是可被直接识别的凭证前缀。命中即拒绝，避免把
// API Key 明文当作账号身份写入指纹或证据（第 13.2.3 节硬性要求）。
var credentialLikePrefixes = []string{
	"sk-", "rk-", "pk-", "Bearer ", "bearer ", "Basic ", "basic ",
	"-----BEGIN",
}

// LooksLikeUpstreamCredential 判断一个字符串是否形似上游凭证。
// 只做保守的可逆性判断：命中明确前缀或明确的密钥头即视为凭证，
// 不按长度启发式误伤真实的十六进制 / UUID 账号 ID。
func LooksLikeUpstreamCredential(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}
	for _, prefix := range credentialLikePrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	lower := strings.ToLower(trimmed)
	for _, marker := range []string{"api_key=", "apikey=", "authorization:", "x-api-key:"} {
		if strings.HasPrefix(lower, marker) {
			return true
		}
	}
	return false
}

// BuildAccountFingerprint 生成稳定、不可逆、非敏感的上游账号指纹。
//
// stableAccountID 必须是上游提供或运营确认的稳定账号标识（如账号 ID、
// tenant ID），不得是 API Key、临时 Token、Cookie 或 Authorization 头。
// 上游不提供稳定账号 ID 时，调用方必须走「显式账号身份策略 + 待验证」
// 链路，而不是用凭证占位（见 UpstreamAccountVerificationResult）。
func BuildAccountFingerprint(channelID int64, provider string, stableAccountID string) (string, error) {
	if channelID <= 0 {
		return "", ErrInvalidChannelID
	}
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" {
		return "", ErrProviderRequired
	}
	stableAccountID = strings.TrimSpace(stableAccountID)
	if stableAccountID == "" {
		return "", ErrAccountIdentityRequired
	}
	if LooksLikeUpstreamCredential(stableAccountID) {
		return "", ErrCredentialUsedAsAccountID
	}
	payload := strings.Join([]string{
		strconv.FormatInt(channelID, 10),
		provider,
		stableAccountID,
	}, ":")
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:]), nil
}

// MustBuildAccountFingerprint 用于测试夹具与已校验的静态配置；生产路径
// 必须使用 BuildAccountFingerprint 显式处理错误，禁止用本函数绕过校验。
func MustBuildAccountFingerprint(channelID int64, provider string, stableAccountID string) string {
	fingerprint, err := BuildAccountFingerprint(channelID, provider, stableAccountID)
	if err != nil {
		panic(err)
	}
	return fingerprint
}
