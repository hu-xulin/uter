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
import { UterLogoPaths } from '@/assets/logo'
import { DEFAULT_LOGO } from '@/lib/constants'
import { cn } from '@/lib/utils'

interface UterBrandLogoProps {
  /**
   * The site-configured logo URL. When it is the bundled default (or empty),
   * the theme-aware inline mark is rendered; an admin-uploaded custom logo is
   * rendered as an <img> so custom branding keeps working.
   */
  src?: string
  alt?: string
  className?: string
  imgClassName?: string
}

/**
 * Theme-aware Uter brand mark.
 *
 * The bundled mark is inline SVG using `currentColor` fed by `--uter-logo-fg`
 * (#181818 light / #F8F8F8 dark, declared in theme.css). This is the only way
 * a logo can follow the active theme: an <img> pointing at a static file can
 * never react to light/dark. The raster assets in `public/` stay the single
 * black master for contexts that cannot inline SVG (favicon, apple-touch,
 * BIMI, email), as required by UDS 8.0 §01.
 */
export function UterBrandLogo({
  src,
  alt = 'Uter',
  className,
  imgClassName,
}: UterBrandLogoProps) {
  const isBundledDefault =
    !src || src === DEFAULT_LOGO || /^\/logo\.png(?:\?|$)/.test(src)

  if (!isBundledDefault) {
    return (
      <img
        src={src}
        alt={alt}
        className={cn('size-full object-contain', imgClassName)}
      />
    )
  }

  return (
    <svg
      viewBox='0 0 1095 1095'
      xmlns='http://www.w3.org/2000/svg'
      role='img'
      aria-label={alt}
      className={cn('size-full', className)}
      style={{ color: 'var(--uter-logo-fg)' }}
    >
      <title>{alt}</title>
      <UterLogoPaths />
    </svg>
  )
}
