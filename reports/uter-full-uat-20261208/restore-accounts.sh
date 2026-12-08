#!/bin/bash
# 恢复 UAT 多角色测试账号的原始密码哈希（幂等，可重复执行）
set -u
cd /Users/lincolnhu/uter
DB=one-api.db
BK=reports/uter-full-uat-20261208/account-hash-backup.txt

echo "=== 恢复前 ==="
sqlite3 "$DB" "select id,username,role,substr(password,1,24) from users where id in (45,46);"

python3 - <<'PY'
import sqlite3, os
db='/Users/lincolnhu/uter/one-api.db'
lines=open('/Users/lincolnhu/uter/reports/uter-full-uat-20261208/account-hash-backup.txt',encoding='utf-8').read().splitlines()
con=sqlite3.connect(db)
cur=con.cursor()
restored=[]
for line in lines:
    p=line.split('|')
    if len(p)<4: continue
    uid=int(p[0]); username=p[1]; pwd=p[3]
    if uid in (45,46):
        cur.execute('update users set password=? where id=?', (pwd, uid))
        restored.append((uid,username))
con.commit(); con.close()
print('已恢复:',restored)
PY

echo "=== 恢复后 ==="
sqlite3 "$DB" "select id,username,role,substr(password,1,24) from users where id in (45,46);"
