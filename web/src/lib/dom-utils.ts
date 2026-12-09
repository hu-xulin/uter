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
export function applyFaviconToDom(url: string) {
  if (typeof document === 'undefined' || !url) return
  try {
    const next = new URL(url, window.location.href).href
    // GitHub-style favicon stack: the SVG/PNG declarations in index.html must
    // survive — only the legacy .ico fallback is refreshed here. Removing all
    // icon links would downgrade modern browsers from vector back to bitmap.
    const ico =
      document.querySelector<HTMLLinkElement>(
        'link[rel~="icon"][type="image/x-icon"]'
      )
    if (ico) {
      if (ico.href !== next) ico.href = next
      return
    }
    const link = document.createElement('link')
    link.rel = 'icon'
    link.type = 'image/x-icon'
    link.href = url
    document.head.appendChild(link)
  } catch {
    // Ignore malformed URLs
  }
}
