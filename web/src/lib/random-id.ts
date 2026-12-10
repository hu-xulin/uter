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
/**
 * 生成 UUID v4 格式的随机标识，在任意上下文都可用。
 *
 * `crypto.randomUUID()` 只在安全上下文（HTTPS / localhost）暴露；通过局域网
 * IP 以 http 访问控制台时该 API 未定义，任何在 render 期直接调用它的组件都会
 * 抛 `TypeError: crypto.randomUUID is not a function` 并整块崩溃（创建渠道
 * 抽屉曾因此 5 个渠道卡片全部打不开）。这里优先用原生 randomUUID，缺失时
 * 退回 `crypto.getRandomValues`（非安全上下文同样可用），避免 Math.random。
 */
export function randomUUID(): string {
  if (typeof globalThis.crypto?.randomUUID === 'function') {
    return globalThis.crypto.randomUUID()
  }
  const bytes = new Uint8Array(16)
  globalThis.crypto.getRandomValues(bytes)
  // RFC 4122 v4：版本位 = 0100，variant 位 = 10xx。
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0'))
  return [
    hex.slice(0, 4).join(''),
    hex.slice(4, 6).join(''),
    hex.slice(6, 8).join(''),
    hex.slice(8, 10).join(''),
    hex.slice(10, 16).join(''),
  ].join('-')
}
