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

import "testing"

// 日志查询时间戳必须统一为秒。绘图日志曾以毫秒下发，导致
// `submit_time >= 1.7e12` 恒为假、列表永远为空——这里把归一化规则锁死。
func TestNormalizeLogQueryTimestamp(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty stays empty", in: "", want: ""},
		{name: "seconds unchanged", in: "1796774400", want: "1796774400"},
		{name: "milliseconds converted", in: "1796774400000", want: "1796774400"},
		{name: "zero unchanged", in: "0", want: "0"},
		{name: "negative unchanged", in: "-1000", want: "-1000"},
		{name: "non numeric unchanged", in: "abc", want: "abc"},
		{name: "boundary below threshold unchanged", in: "99999999999", want: "99999999999"},
		{name: "boundary above threshold converted", in: "100000000001", want: "100000000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeLogQueryTimestamp(tc.in); got != tc.want {
				t.Fatalf("normalizeLogQueryTimestamp(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseLogQueryTimestamp(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int64
	}{
		{name: "seconds", in: "1796774400", want: 1796774400},
		{name: "milliseconds normalized", in: "1796774400000", want: 1796774400},
		{name: "invalid becomes zero", in: "not-a-number", want: 0},
		{name: "empty becomes zero", in: "", want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseLogQueryTimestamp(tc.in); got != tc.want {
				t.Fatalf("parseLogQueryTimestamp(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}
