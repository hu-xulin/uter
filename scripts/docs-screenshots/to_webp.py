#!/usr/bin/env python3
# Copyright (C) 2023-2026 Uter.ai
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU Affero General Public License as
# published by the Free Software Foundation, either version 3 of the
# License, or (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
# GNU Affero General Public License for more details.
#
# You should have received a copy of the GNU Affero General Public License
# along with this program. If not, see <https://www.gnu.org/licenses/>.
#
# For commercial licensing, please contact support@uter.ai
"""把 capture-user-guide.mjs 产出的 PNG 转成文档站用的 WebP。

采集脚本输出 `/tmp/userguide-shots/<locale>/<theme>/<slug>/<file>.png`
（1600×900 PNG），文档站实际引用的是
`web/public/user-guide/<locale>/<slug>/<theme>/<file>.webp`。
本脚本负责这一步搬运 + 有损压缩，参数与既有资产保持一致（1600×900、VP8 有损）。

用法：

    # 全量转换（默认读 /tmp/userguide-shots，写 web/public/user-guide）
    python3 scripts/docs-screenshots/to_webp.py

    # 只转某几个 slug / 某个组合
    python3 scripts/docs-screenshots/to_webp.py --slugs keys,wallet --themes light

    # 只检查资产是否齐备，不写文件
    python3 scripts/docs-screenshots/to_webp.py --check

依赖：`cwebp`（libwebp）。macOS 上 `brew install webp` 即可。
"""

from __future__ import annotations

import argparse
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
WEB_ROOT = REPO_ROOT / "web"
DEFAULT_SOURCE = Path("/tmp/userguide-shots")
ASSET_ROOT = WEB_ROOT / "public" / "user-guide"

# 截图只有 zh / en 两套语言目录，zh-TW 复用 zh，其余语言复用 en。
LOCALES = ("zh", "en")
THEMES = ("light", "dark")
EXPECTED_SIZE = (1600, 900)

# 与既有资产对齐：VP8 有损、质量 82、最慢压缩、无元数据。
WEBP_QUALITY = "82"
WEBP_METHOD = "6"


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--source", default=str(DEFAULT_SOURCE), help="PNG 采集目录"
    )
    parser.add_argument(
        "--dest", default=str(ASSET_ROOT), help="WebP 输出目录"
    )
    parser.add_argument("--locales", default=",".join(LOCALES))
    parser.add_argument("--themes", default=",".join(THEMES))
    parser.add_argument("--slugs", default="", help="逗号分隔，缺省为全部")
    parser.add_argument(
        "--check", action="store_true", help="只校验，不转换不写入"
    )
    return parser.parse_args()


def png_size(path: Path) -> tuple[int, int]:
    """读 PNG 头里的宽高，避免为了校验引入 Pillow 依赖。"""
    with path.open("rb") as handle:
        header = handle.read(24)
    if len(header) < 24 or header[:8] != b"\x89PNG\r\n\x1a\n":
        raise ValueError(f"不是合法的 PNG：{path}")
    width = int.from_bytes(header[16:20], "big")
    height = int.from_bytes(header[20:24], "big")
    return width, height


def convert(png: Path, webp: Path, check_only: bool) -> str:
    width, height = png_size(png)
    if (width, height) != EXPECTED_SIZE:
        raise ValueError(
            f"尺寸不符（期望 {EXPECTED_SIZE[0]}×{EXPECTED_SIZE[1]}，"
            f"实际 {width}×{height}）：{png}"
        )
    if check_only:
        return "checked"
    webp.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        [
            "cwebp",
            "-q",
            WEBP_QUALITY,
            "-m",
            WEBP_METHOD,
            "-sharp_yuv",
            "-metadata",
            "none",
            "-quiet",
            str(png),
            "-o",
            str(webp),
        ],
        check=True,
    )
    return "converted"


def main() -> int:
    args = parse_args()
    source = Path(args.source)
    dest = Path(args.dest)
    locales = [item for item in args.locales.split(",") if item]
    themes = [item for item in args.themes.split(",") if item]
    only_slugs = {item for item in args.slugs.split(",") if item}

    if not source.is_dir():
        print(f"采集目录不存在：{source}", file=sys.stderr)
        return 1

    converted = 0
    checked = 0
    failures: list[str] = []

    for locale in locales:
        for theme in themes:
            theme_dir = source / locale / theme
            if not theme_dir.is_dir():
                failures.append(f"缺少组合目录：{theme_dir}")
                continue
            for slug_dir in sorted(p for p in theme_dir.iterdir() if p.is_dir()):
                slug = slug_dir.name
                if only_slugs and slug not in only_slugs:
                    continue
                pngs = sorted(slug_dir.glob("*.png"))
                if not pngs:
                    failures.append(f"{locale}/{theme}/{slug} 没有 PNG")
                    continue
                for png in pngs:
                    webp = dest / locale / slug / theme / f"{png.stem}.webp"
                    try:
                        result = convert(png, webp, args.check)
                    except (ValueError, subprocess.CalledProcessError) as exc:
                        failures.append(str(exc))
                        continue
                    if result == "converted":
                        converted += 1
                    else:
                        checked += 1

    if failures:
        print("以下条目未通过：", file=sys.stderr)
        for item in failures:
            print(f"  - {item}", file=sys.stderr)
        return 1

    if args.check:
        print(f"校验通过：{checked} 张 PNG 规格正确")
    else:
        print(f"转换完成：{converted} 张 WebP → {dest}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
