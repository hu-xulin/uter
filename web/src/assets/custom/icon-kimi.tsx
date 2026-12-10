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
 * 主题自适应的 Kimi 产品 logo。
 *
 * `@lobehub/icons` 的 `Kimi.Color` 把主字形写死成 `#fff`：它是「深色背景专用」
 * 资产，放在浅色卡片上只剩一个蓝色小方块。`Kimi.Avatar` 虽然可读，但用纯黑
 * 圆形背景承载白色字形，在深色主题下黑底与页面背景融为一体，看起来像一团
 * 没有边界的白字。
 *
 * 这里保留官方 SVG 的几何形状与品牌蓝方块 `#1783FF`，只把主字形的填充改为
 * `currentColor`：浅色主题下自动取深色文字色，深色主题下自动取浅色文字色，
 * 两种主题都能清晰识别，也不再需要固定背景圆。
 */
export function IconKimi(props: { size?: number }) {
  const size = props.size ?? 20
  return (
    <svg
      width={size}
      height={size}
      viewBox='0 0 24 24'
      xmlns='http://www.w3.org/2000/svg'
      aria-hidden='true'
      focusable='false'
    >
      <path
        d='M21.846 0a1.923 1.923 0 110 3.846H20.15a.226.226 0 01-.227-.226V1.923C19.923.861 20.784 0 21.846 0z'
        fill='#1783FF'
      />
      <path
        d='M11.065 11.199l7.257-7.2c.137-.136.06-.41-.116-.41H14.3a.164.164 0 00-.117.051l-7.82 7.756c-.122.12-.302.013-.302-.179V3.82c0-.127-.083-.23-.185-.23H3.186c-.103 0-.186.103-.186.23V19.77c0 .128.083.23.186.23h2.69c.103 0 .186-.102.186-.23v-3.25c0-.069.025-.135.069-.178l2.424-2.406a.158.158 0 01.205-.023l6.484 4.772a7.677 7.677 0 003.453 1.283c.108.012.2-.095.2-.23v-3.06c0-.117-.07-.212-.164-.227a5.028 5.028 0 01-2.027-.807l-5.613-4.064c-.117-.078-.132-.279-.028-.381z'
        fill='currentColor'
      />
    </svg>
  )
}
