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
import type { SVGProps } from 'react'

type IconProps = SVGProps<SVGSVGElement> & {
  size?: number
}

/**
 * Uter-Bailian channel glyph (Alibaba Bailian catalogue family).
 *
 * UDS 10-ICONOGRAPHY-STANDARD: the glyph inherits `currentColor` and never
 * hard-codes a palette value, so it stays legible in both light and dark
 * themes. Sizing is left to the caller (default 20px = --ds-icon-sm).
 */
export function IconUterBailian({ size = 20, ...props }: IconProps) {
  return (
    <svg
      viewBox='0 0 1024 1024'
      xmlns='http://www.w3.org/2000/svg'
      width={size}
      height={size}
      fill='currentColor'
      aria-hidden='true'
      focusable='false'
      {...props}
    >
      <path d='M900.33145 209.522112l-148.325857-85.680899-432.179829 249.556016L511.919908 484.289684 900.33145 259.881236l0.639887-0.319944a28.602959 28.602959 0 0 0-0.639887-50.103169z m-388.411542 330.181805l-428.724438 247.508377c5.758985 5.822974 12.221846 10.942071 19.324594 15.165327v0.063989l0.255955 0.191966 168.930226 97.518812 432.243817-249.556016L511.919908 539.703917z m456.175599 63.476812a28.602959 28.602959 0 0 0-42.488512-24.955601l-605.845219 349.634377 144.6785 83.505282 0.383932 0.255955 0.255955 0.127977a95.535162 95.535162 0 0 0 94.063422-0.255955l0.319943-0.191966 0.319944-0.191966 360.192516-207.963346 0.639887-0.383933a95.983083 95.983083 0 0 0 47.479632-82.865395V603.180729zM463.864378 511.996801L59.135711 278.309988A97.262857 97.262857 0 0 0 55.68032 304.033454v415.926693c0 8.894432 1.279774 17.468921 3.51938 25.659478L463.864378 511.996801zM271.770234 345.626123l432.243817-249.556015L558.503697 12.116904a95.727128 95.727128 0 0 0-93.231568 0L105.335568 219.888285A97.262857 97.262857 0 0 0 83.19547 236.845296L271.770234 345.626123z' />
    </svg>
  )
}
