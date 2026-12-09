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
 * evenodd path). Uses `currentColor` instead of the master's #181818 so the
 * small 16-20px glyph stays legible in dark themes, matching the sibling
 * UterBailian / UterClaude / UterGPT icons. The raster, SVG and BIMI copies
 * (`web/public/logo.{svg,png}`, `uter-bimi.svg`) keep the master's black.
 */
export function UterLogoPaths() {
  return (
    <path
      d='M1094.83 537.12C1094.83 538.38 1094.83 539.64 1094.83 540.9C1082.32 556.71 1054.51 561.21 1035.61 565.27C986.29 575.85 935.8 579.7 885.67 584.42C817.89 590.8 749.53 592.54 681.5 594.18C615.59 595.78 549.36 597.5 483.45 595.46C468.14 594.98 452.81 595.23 437.5 594.85C398.82 593.88 360.16 592.56 321.5 591.18C298.68 590.37 275.61 589.82 252.89 587.52C235.82 585.8 218.61 585.15 201.5 583.86C153.38 580.22 104.69 575.2 57.54 564.84C42.48 561.53 26.54 557.94 12.81 550.65C8.45 548.34 0.77 544.42 1.13 538.52C1.44 533.37 7.84 530.33 11.8 528.32C24.05 522.1 39.1 520.28 52.5 518.09C108.23 508.99 160.08 501.98 204 462.5C225.69 443 242.45 418.64 260.05 395.57C279.96 369.46 302.66 345.39 328.03 324.51C411.42 255.88 525.25 228.34 630.42 255.22C671.57 265.74 710.11 284.39 744.91 308.56C777.09 330.91 805.39 359.16 829.73 389.76C854.15 420.46 875.24 454.88 908.59 476.96C942.12 499.15 982.23 508.96 1021.51 514.81C1036.95 517.1 1052.46 518.96 1067.64 522.74C1078.04 525.33 1088.08 528.63 1094.83 537.12ZM535.66 331.4C512.76 333.87 490.61 337.72 468.8 345.38C413.24 364.88 369.04 403.14 338.7 453.23C329.59 468.26 320.61 483.71 313.21 499.69C311.14 504.15 305 511.57 307.94 516.55C311.05 521.84 327.23 521.77 333.01 522.5C358.6 525.75 384.4 526.31 410.08 528.49C434.44 530.56 459.06 530.77 483.5 531.35C554.62 533.05 625.47 531.35 696.5 527.95C719.91 526.83 743.22 524.71 766.5 522.19C772.4 521.55 786.52 521.78 789.97 516.41C793.25 511.32 786.1 502.28 783.84 497.65C775.03 479.62 765.11 462.15 754.07 445.4C715.26 386.47 657.13 344.77 586.62 333.68C569.93 331.05 552.53 329.58 535.66 331.4ZM311.72 630.34C315.21 629.64 318.95 629.64 322.5 629.9C347.79 631.79 355.18 653.15 367.66 670.8C377.29 684.44 387.39 697.4 399.36 709.11C443.77 752.55 506.7 775.02 568.5 769.82C624.13 765.13 675.09 736.64 711.97 695.46C720.17 686.3 727.58 676.04 734.17 665.68C741.01 654.93 746.57 644.13 758.06 637.57C785.39 621.97 821.49 640.28 818.58 673.32C817.5 685.58 810.58 696.72 804.65 707.18C788.51 735.66 765.56 761.09 740.19 781.67C671.27 837.58 578.15 863.51 490.55 844.81C444.27 834.93 401.21 814.61 363.67 785.88C330.48 760.48 300.12 725.52 283.57 686.91C272.99 662.21 284.76 635.69 311.72 630.34Z'
      fill='currentColor'
      fillRule='evenodd'
      stroke='currentColor'
      strokeWidth='0.25'
      strokeLinejoin='round'
    />
  )
}
