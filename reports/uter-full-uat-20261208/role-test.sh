#!/bin/bash
# 多角色权限实测：临时改密 -> 浏览器实测 -> 恢复原哈希
# 仅修改 one-api.db 中 qa_admin(46)/qa_user(45) 的 password 字段，角色/状态不变
set -u
cd /Users/lincolnhu/uter
DB=one-api.db
BACKUP=reports/uter-full-uat-20261208/account-hash-backup.txt
ADMIN_HASH='$argon2id$v=19$m=19456,t=2,p=1$R1gLJRpB+NwbQnS715jWfw$rPoNjCbOEklAHWoE+3Ya+tW8TA07URH77KIfpFcnXNE'
USER_HASH='$argon2id$v=19$m=19456,t=2,p=1$URx90aTBQYlQsQXLQVdnVQ$2MDWGRbj8n+TxFRosi1tA+ERcbH8r9qhgoCRVQjUs0I'

echo "=== 改密前状态 ==="
sqlite3 "$DB" "select id,username,role,status,substr(password,1,20) from users where id in (45,46);"
sqlite3 "$DB" "update users set password='$ADMIN_HASH' where id=46;"
sqlite3 "$DB" "update users set password='$USER_HASH' where id=45;"
echo "=== 改密后状态 ==="
sqlite3 "$DB" "select id,username,role,status,substr(password,1,20) from users where id in (45,46);"
