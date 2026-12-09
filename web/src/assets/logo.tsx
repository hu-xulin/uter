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
 * The Uter brand mark geometry, shared by every inline rendering of the logo
 * (header icon, sidebar, channel-type icons) so they can never drift apart.
 *
 * Transcribed verbatim from the approved `uter_logo.svg` master (single
 * evenodd path, 800x800). Uses `currentColor` instead of the master's #181818 so the
 * small 16-20px glyph stays legible in dark themes, matching the sibling
 * UterBailian / UterClaude / UterGPT icons. The raster, SVG and BIMI copies
 * (`web/public/logo.{svg,png}`, `uter-bimi.svg`) keep the master's black.
 */
export function UterLogoPaths() {
  return (
    <path
      d='M799.88 388.77C799.88 389.73 799.88 390.7 799.88 391.67C798.74 393.82 798.05 395.92 796.35 397.81C787.26 407.89 765.93 413.63 753.04 416.69C711.86 426.47 670.13 431.33 628.11 435.74C562.53 442.62 496.22 444.73 430.32 445.3C339.18 446.09 248.15 442.88 157.44 434.2C119.34 430.55 81.13 425.43 43.99 416C28.25 412 8.97 406.99 0.12 392.42C0.12 391.15 0.12 389.87 0.12 388.6C1.24 386.76 2.04 384.69 3.53 383.07C14.48 371.13 42.77 366.2 58.08 362.39C77.67 357.51 96.17 347.22 110.48 332.94C130.77 312.71 138.27 285.61 152 261.24C168.19 232.53 189.66 206.57 214.61 185.05C284.86 124.46 383.69 101.79 473.51 125.28C521.16 137.74 565.12 162.66 600.58 196.86C622.32 217.84 641.03 242.87 654.85 269.75C665.59 290.66 672.59 313.03 689.08 330.45C703.47 345.67 721.95 356.48 742.09 362.14C757.5 366.46 787.02 371.33 797.38 384.36C798.45 385.71 799.02 387.41 799.88 388.77ZM392.81 196.13C320.17 200.31 258.36 237.26 221.73 300.29C213.3 314.8 206.97 330.56 202.49 346.7C201.05 351.89 197.39 359.37 200.69 364.4C204.73 370.54 215.67 371.47 222.19 372.93C243.98 377.81 266.7 379.99 288.95 381.51C366.79 386.85 444.23 386.07 522.01 380.53C541.57 379.13 561.31 376.85 580.48 372.68C586.74 371.32 596.9 370.19 601.15 364.78C605.37 359.42 601.09 350.7 599.4 344.98C594.33 327.88 587.22 311.97 578.39 296.49C541.85 232.47 466.21 191.91 392.81 196.13ZM180.89 476.53C196.08 473.82 211.19 482.16 219.84 494.36C224.04 500.28 227.11 506.95 231.18 512.97C240.05 526.1 249.79 539.08 261.3 550.03C304.19 590.81 360.64 611.56 419.73 606.93C472.26 602.83 517.28 576.29 552.61 538.36C560.83 529.54 568.06 519.27 574.51 509.11C580.85 499.12 585.94 489.18 596.74 483.16C623.54 468.22 657.14 487.88 652.77 519.45C651.22 530.68 643.91 542.06 638.22 551.63C623.07 577.11 602.39 599.87 579.39 618.48C506.68 677.34 415.43 696.16 325.13 671.74C289.56 662.13 255.38 643.32 226.5 620.62C198.96 598.98 167 562.88 153.94 530.19C152.25 525.96 150.37 521.47 149.94 516.89C148.09 497.2 161.53 479.98 180.89 476.53Z'
      fill='currentColor'
      fillRule='evenodd'
      stroke='currentColor'
      strokeWidth='0.25'
      strokeLinejoin='round'
    />
  )
}
