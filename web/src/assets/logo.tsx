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
 * evenodd path, 770x770). Uses `currentColor` instead of the master's #181818 so the
 * small 16-20px glyph stays legible in dark themes, matching the sibling
 * UterBailian / UterClaude / UterGPT icons. The raster, SVG and BIMI copies
 * (`web/public/logo.{svg,png}`, `uter-bimi.svg`) keep the master's black.
 */
export function UterLogoPaths() {
  return (
    <path
      d='M375.86 102.28C471.6 98.46 564.56 145 619.87 222.9C630.39 237.71 639.51 253.91 646.66 270.61C653.23 285.97 657.86 302.33 668.75 315.4C676.65 324.87 686.26 332.83 697.57 337.87C704.25 340.83 711.57 342.19 718.52 344.32C729.89 347.8 741.33 352.39 751.62 358.39C763.16 365.13 774.67 377.92 764.99 391.23C755.53 404.22 737.79 409.91 723.37 415.09C688.68 427.56 651.28 432.91 614.96 438.22C551.55 447.49 487.02 451.07 422.97 452.22C338.95 453.73 254.61 450.78 171.23 440.28C129.66 435.05 86.83 429.1 47.13 415.26C32.31 410.09 13.59 404.2 4.27 390.53C-4.68 377.39 7.28 364.82 18.38 358.39C28.03 352.79 38.32 348.78 48.82 345.12C54.92 343 61.33 341.94 67.47 339.96C79.49 336.09 90.82 328.38 99.37 319.11C111.33 306.12 116.48 289.93 123.24 274.05C130.92 255.99 141.13 238.41 152.38 222.34C203.22 149.73 287.86 105.8 375.86 102.28ZM374.65 182.46C358.91 183.71 343.39 185.54 328.26 190.18C269.79 208.1 225.65 247.11 198.71 301.76C190.65 318.12 184.37 337.38 181.87 355.44C181.1 361.01 178.37 368.85 181.96 373.89C186.78 380.67 198.44 383.13 205.99 385.03C227.35 390.39 249.19 392.97 271.08 395.17C314.87 399.56 359.27 400.97 403.28 399.98C438.8 399.18 474.53 398.68 509.81 394.15C529.44 391.63 548.91 389.37 568.06 384.26C574.9 382.43 584.63 380.35 589.3 374.49C593.56 369.13 590.37 358.74 589.23 352.65C585.68 333.64 579.65 315.65 571.3 298.23C540.09 233.04 474.25 187.46 401.88 182.99C392.79 182.43 383.76 181.74 374.65 182.46ZM178.39 480.52C203.92 476.99 212.97 496.91 225.84 513.56C233.94 524.04 243.28 534.44 253.48 542.91C296.42 578.57 351.13 599.22 407.5 592.66C452.19 587.46 495.25 567.05 527.38 535.48C536.1 526.92 544.37 517.48 551.52 507.57C558.01 498.59 562.87 489.49 573.08 484.17C599.45 470.42 630.3 493.61 627.79 522.13C626.73 534.08 619.18 544.21 612.37 553.62C597.35 574.38 579.45 592.35 559.41 608.25C460.55 686.67 320.69 686.88 219.59 612.63C198.18 596.92 179.05 577.84 163.01 556.71C157.41 549.33 150.81 541.68 147.39 532.95C138.19 509.4 153.78 483.93 178.39 480.52Z'
      fill='currentColor'
      fillRule='evenodd'
      stroke='currentColor'
      strokeWidth='0.25'
      strokeLinejoin='round'
    />
  )
}
