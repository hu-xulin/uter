#!/usr/bin/env python3
"""用户指南截图演示数据（幂等，可重复执行）。

为「用户指南截图」专用账号准备一份稳定的演示数据，使文档截图里
密钥列表、使用日志、数据看板、订单历史、签到日历等页面有内容可展示。

数据全部带固定标识（request_id 前缀 UG-DEMO-、trade_no 前缀 UGDEMO、
quota_data.node_name='userguide-demo'、checkin 日期固定），重复执行
不会重复插入，也不会覆盖真实记录。

用法：
    python3 scripts/docs-screenshots/seed_userguide_demo_data.py [--user-id 4] [--db uter.db]

说明：这是演示数据，不是真实计费记录；脚本只写本地 SQLite 库，
不触碰上游服务、不产生真实扣费。
"""

import argparse
import json
import os
import secrets
import sqlite3
import string
import time
from datetime import datetime, timedelta, timezone

DEMO_KEYS = [
    ("移动端", 50000),      # $0.1
    ("CLI 工具", 200000),   # $0.4
    ("Web 应用", 500000),   # $1
]

DEMO_LOGS = [
    # (标记, 模型, 密钥名, prompt_tokens, completion_tokens, quota, 耗时秒, 流式, 距今秒)
    ("UG-DEMO-L1", "MiniMax-H3", "移动端", 128, 96, 2400, 1, 0, 7 * 3600),
    ("UG-DEMO-L2", "claude-haiku-4-5", "CLI 工具", 86, 210, 3600, 2, 1, 5 * 3600 + 1200),
    ("UG-DEMO-L3", "MiniMax-M2.5", "Web 应用", 340, 512, 8000, 3, 1, 4 * 3600),
    ("UG-DEMO-L4", "MiniMax-H3", "Web 应用", 64, 128, 1600, 1, 0, 2 * 3600),
    ("UG-DEMO-L5", "claude-haiku-4-5", "CLI 工具", 1200, 800, 12000, 4, 1, 900),
]

DEMO_ORDERS = [
    ("UGDEMO0001", 10, 68.8, "alipay", "success", 3),
    ("UGDEMO0002", 50, 344.0, "wxpay", "pending", 0),
    ("UGDEMO0003", 10, 68.8, "alipay", "expired", 10),
]


def random_token_key() -> str:
    alphabet = string.ascii_letters + string.digits
    return "".join(secrets.choice(alphabet) for _ in range(48))


def ensure_tokens(db: sqlite3.Connection, user_id: int) -> dict[str, int]:
    ids: dict[str, int] = {}
    for name, remain in DEMO_KEYS:
        row = db.execute(
            "select id from tokens where user_id=? and name=? order by id limit 1",
            (user_id, name),
        ).fetchone()
        if row:
            ids[name] = row[0]
            continue
        now = int(time.time())
        cur = db.execute(
            """insert into tokens
               (user_id, name, `key`, created_time, accessed_time, expired_time,
                remain_quota, unlimited_quota, used_quota, `group`, model_limits_enabled,
                model_limits, allow_ips, status)
               values (?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
            (user_id, name, random_token_key(), now, now, -1, remain, 0, 0,
             "default", 0, "", "", 1),
        )
        ids[name] = cur.lastrowid
    return ids


def seed_logs(db: sqlite3.Connection, user_id: int, username: str, token_ids: dict[str, int]) -> None:
    now = int(time.time())
    for marker, model, token_name, pt, ct, quota, use_time, is_stream, ago in DEMO_LOGS:
        exists = db.execute("select 1 from logs where request_id=?", (marker,)).fetchone()
        if exists:
            continue
        other = {
            "content_parts": [{"key": "Model test"}],
            "group_ratio": 1,
            "model_ratio": 0.1,
            "completion_ratio": 2,
            "request_path": "/v1/chat/completions",
            "upstream_model_name": model,
        }
        db.execute(
            """insert into logs
               (user_id, created_at, type, content, username, token_name, model_name, quota,
                prompt_tokens, completion_tokens, use_time, is_stream, channel_id, channel_name,
                token_id, `group`, ip, request_id, other, cache_read_tokens, cache_write_tokens)
               values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
            (user_id, now - ago, 2, "Model test", username, token_name, model, quota,
             pt, ct, use_time, is_stream, 1512, "优特-Router", token_ids.get(token_name, 0),
             "default", "127.0.0.1", marker, json.dumps(other, ensure_ascii=False), 0, 0),
        )


def seed_quota_data(db: sqlite3.Connection, user_id: int, username: str) -> None:
    """按天聚合用量，供数据看板/图表读取（node_name 作为演示标识）。"""
    today = datetime.now(timezone.utc).replace(hour=0, minute=0, second=0, microsecond=0)
    plan = [
        (0, [("MiniMax-H3", 6200, 4, 4800), ("claude-haiku-4-5", 9800, 3, 7200), ("MiniMax-M2.5", 12400, 2, 9600)]),
        (1, [("MiniMax-H3", 8400, 5, 6400), ("claude-haiku-4-5", 11200, 4, 8800)]),
        (2, [("MiniMax-H3", 7600, 4, 5800), ("MiniMax-M2.5", 15200, 3, 11200)]),
        (3, [("claude-haiku-4-5", 13600, 6, 10400), ("MiniMax-H3", 5200, 3, 4000)]),
        (4, [("MiniMax-H3", 6800, 4, 5200), ("MiniMax-M2.5", 10800, 2, 8400)]),
        (5, [("claude-haiku-4-5", 9200, 3, 7000)]),
        (6, [("MiniMax-H3", 4800, 3, 3600), ("claude-haiku-4-5", 6400, 2, 4800)]),
    ]
    for offset, rows in plan:
        day = today - timedelta(days=offset)
        ts = int(day.timestamp())
        for model, tokens, count, quota in rows:
            exists = db.execute(
                """select 1 from quota_data
                   where user_id=? and model_name=? and created_at=? and node_name='userguide-demo'""",
                (user_id, model, ts),
            ).fetchone()
            if exists:
                continue
            db.execute(
                """insert into quota_data
                   (user_id, username, model_name, created_at, use_group, token_id, channel_id,
                    node_name, token_used, count, quota, cache_read_tokens, cache_creation_tokens)
                   values (?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                (user_id, username, model, ts, "default", 0, 1512,
                 "userguide-demo", tokens, count, quota, 0, 0),
            )


def seed_orders(db: sqlite3.Connection, user_id: int) -> None:
    now = int(time.time())
    for trade_no, amount, money, method, status, days_ago in DEMO_ORDERS:
        exists = db.execute("select 1 from top_ups where trade_no=?", (trade_no,)).fetchone()
        if exists:
            continue
        created = now - days_ago * 86400 - 1800
        completed = created + 60 if status == "success" else 0
        db.execute(
            """insert into top_ups
               (user_id, amount, money, trade_no, payment_method, payment_provider,
                create_time, complete_time, status)
               values (?,?,?,?,?,?,?,?,?)""",
            (user_id, amount, money, trade_no, method, method, created, completed, status),
        )


def seed_checkins(db: sqlite3.Connection, user_id: int) -> None:
    today = datetime.now()
    for offset, quota in ((6, 3200), (4, 1800), (2, 4500)):
        day = (today - timedelta(days=offset)).strftime("%Y-%m-%d")
        created = int((today - timedelta(days=offset)).timestamp())
        db.execute(
            "insert or ignore into checkins (user_id, checkin_date, quota_awarded, created_at) values (?,?,?,?)",
            (user_id, day, quota, created),
        )


DEMO_TASKS = [
    # (task_id, platform, action, status, progress, quota, prompt, fail_reason, 距今秒)
    ("UG-DEMO-T1", "suno", "MUSIC", "SUCCESS", "100%", 18000,
     "轻快的电子流行乐，女声，夏日氛围，副歌抓耳", "", 3 * 3600),
    ("UG-DEMO-T2", "suno", "LYRICS", "FAILURE", "0%", 0,
     "为一首关于城市夜景的民谣写主歌与副歌", "上游服务超时，已自动退还额度", 6 * 3600),
    ("UG-DEMO-T3", "suno", "MUSIC", "IN_PROGRESS", "65%", 18000,
     "温暖的钢琴独奏，适合深夜阅读", "", 600),
]


def seed_tasks(db: sqlite3.Connection, user_id: int) -> None:
    now = int(time.time())
    for task_id, platform, action, status, progress, quota, prompt, fail_reason, ago in DEMO_TASKS:
        exists = db.execute("select 1 from tasks where task_id=?", (task_id,)).fetchone()
        if exists:
            continue
        submit = now - ago
        finish = submit + 900 if status in ("SUCCESS", "FAILURE") else 0
        db.execute(
            """insert into tasks
               (created_at, updated_at, task_id, platform, user_id, `group`, channel_id, quota,
                action, status, fail_reason, submit_time, start_time, finish_time, progress,
                properties, private_data, data, billing_state)
               values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
            (submit, finish or submit, task_id, platform, user_id, "default", 1512, quota,
             action, status, fail_reason, submit, submit + 20, finish, progress,
             json.dumps({"prompt": prompt}, ensure_ascii=False), "{}", "{}", "settled"),
        )


DEMO_DRAWINGS = [
    # (mj_id, action, prompt, status, progress, quota, image, 距今秒)
    ("UG-DEMO-M1", "IMAGINE", "黄昏下的海边灯塔，电影感光影，超广角", "SUCCESS", "100%", 12000,
     "/user-guide/_demo/art-1.webp", 4 * 3600),
    ("UG-DEMO-M2", "IMAGINE", "极简几何风格的品牌插画，紫蓝渐变", "SUCCESS", "100%", 12000,
     "/user-guide/_demo/art-2.webp", 8 * 3600),
]


def seed_drawings(db: sqlite3.Connection, user_id: int) -> None:
    now = int(time.time())
    for mj_id, action, prompt, status, progress, quota, image, ago in DEMO_DRAWINGS:
        exists = db.execute("select 1 from midjourneys where mj_id=?", (mj_id,)).fetchone()
        if exists:
            continue
        submit = now - ago
        db.execute(
            """insert into midjourneys
               (code, user_id, action, mj_id, prompt, prompt_en, description, state, submit_time,
                start_time, finish_time, image_url, video_url, video_urls, status, progress,
                fail_reason, channel_id, quota, buttons, properties, token_id)
               values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
            (1, user_id, action, mj_id, prompt, prompt, "", "", submit,
             submit + 10, submit + 300, image, "", "[]", status, progress,
             "", 1512, quota, "[]", "{}", 0),
        )


def ensure_demo_artifacts(public_root: str) -> None:
    """生成两张本地占位产物图，避免绘图日志指向外链。"""
    try:
        from PIL import Image, ImageDraw
    except ImportError:
        print("Pillow 不可用，跳过占位产物图")
        return
    out_dir = os.path.join(public_root, "user-guide", "_demo")
    os.makedirs(out_dir, exist_ok=True)
    palettes = [((255, 183, 94), (94, 129, 255)), ((139, 92, 246), (56, 189, 248))]
    for idx, (c1, c2) in enumerate(palettes, start=1):
        target = os.path.join(out_dir, f"art-{idx}.webp")
        if os.path.exists(target):
            continue
        size = 640
        img = Image.new("RGB", (size, size))
        draw = ImageDraw.Draw(img)
        for y in range(size):
            ratio = y / (size - 1)
            color = tuple(int(c1[i] + (c2[i] - c1[i]) * ratio) for i in range(3))
            draw.line([(0, y), (size, y)], fill=color)
        draw.ellipse([size * 0.18, size * 0.18, size * 0.82, size * 0.82], outline=(255, 255, 255), width=6)
        img.save(target, "WEBP", quality=86)
        print(f"占位产物图: {target}")



def sync_counters(db: sqlite3.Connection, user_id: int) -> None:
    total, count = db.execute(
        "select coalesce(sum(quota),0), count(*) from logs where user_id=? and request_id like 'UG-DEMO-L%'",
        (user_id,),
    ).fetchone()
    db.execute("update users set used_quota=?, request_count=? where id=?", (total, count, user_id))
    db.execute(
        """update tokens set used_quota=(
             select coalesce(sum(quota),0) from logs where token_id=tokens.id and request_id like 'UG-DEMO-L%')
           where user_id=?""",
        (user_id,),
    )


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--user-id", type=int, default=4)
    parser.add_argument("--db", default="uter.db")
    parser.add_argument("--public-root", default="web/public")
    args = parser.parse_args()

    db = sqlite3.connect(args.db)
    row = db.execute("select id, username, ifnull(email,'') from users where id=?", (args.user_id,)).fetchone()
    if not row:
        raise SystemExit(f"user {args.user_id} not found")
    _, username, email = row
    if email:
        raise SystemExit(f"user {args.user_id} has an email bound; refusing to seed (screenshots must not expose email)")

    ensure_demo_artifacts(args.public_root)
    token_ids = ensure_tokens(db, args.user_id)
    seed_logs(db, args.user_id, username, token_ids)
    seed_quota_data(db, args.user_id, username)
    seed_orders(db, args.user_id)
    seed_checkins(db, args.user_id)
    seed_tasks(db, args.user_id)
    seed_drawings(db, args.user_id)
    sync_counters(db, args.user_id)
    db.commit()

    logs, total = db.execute(
        "select count(*), coalesce(sum(quota),0) from logs where user_id=? and request_id like 'UG-DEMO-L%'",
        (args.user_id,),
    ).fetchone()
    tasks = db.execute("select count(*) from tasks where user_id=? and task_id like 'UG-DEMO-%'", (args.user_id,)).fetchone()[0]
    drawings = db.execute("select count(*) from midjourneys where user_id=? and mj_id like 'UG-DEMO-%'", (args.user_id,)).fetchone()[0]
    print(f"user={args.user_id} username={username} keys={len(token_ids)} demo_logs={logs} demo_quota={total} tasks={tasks} drawings={drawings}")


if __name__ == "__main__":
    main()
