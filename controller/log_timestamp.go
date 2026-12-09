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
package controller

import "strconv"

// millisecondTimestampThreshold 是秒级时间戳的合理上限的分界。
// 1e11 秒约等于公元 5138 年，任何超过它的正整数都只能是毫秒（13 位）。
const millisecondTimestampThreshold int64 = 100_000_000_000

// normalizeLogQueryTimestamp 把日志查询（使用日志 / 审计 / 任务 / 绘图）里的
// start_timestamp / end_timestamp 统一归一化为秒。
//
// 背景：绘图日志的 submit_time 以秒入库，查询也是直接拿参数与 submit_time 比较。
// 前端一度把绘图日志的时间范围以毫秒下发，`submit_time >= 1.7e12` 恒为假，
// 于是「绘图日志」列表永远是空的——数据在库里，只是被过滤掉了。
//
// 这里做幂等归一化而不是拒绝请求：秒值原样返回，13 位毫秒值整除 1000，
// 非法值原样返回交由下层查询处理（与历史行为一致）。前端口径已在
// web/src/features/usage-logs/lib/utils.ts 统一为秒，本函数是服务端兜底，
// 防止其它客户端/历史缓存再次踩同一个坑。
func normalizeLogQueryTimestamp(raw string) string {
	if raw == "" {
		return raw
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return raw
	}
	if value > millisecondTimestampThreshold {
		return strconv.FormatInt(value/1000, 10)
	}
	return raw
}

// parseLogQueryTimestamp 是 normalizeLogQueryTimestamp 的 int64 版本，
// 供直接以数值构造查询条件的日志接口使用（使用日志 / 审计 / 任务）。
func parseLogQueryTimestamp(raw string) int64 {
	value, err := strconv.ParseInt(normalizeLogQueryTimestamp(raw), 10, 64)
	if err != nil {
		return 0
	}
	return value
}
