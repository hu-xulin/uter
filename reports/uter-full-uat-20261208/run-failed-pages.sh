#!/bin/bash
cd /Users/lincolnhu/uter
BASE=reports/uter-full-uat-20261208
while read -r name; do
  [ -z "$name" ] && continue
  F="$BASE/single/${name}.js"
  [ -f "$F" ] || continue
  SESSION="rp${name#page-}"
  ./$BASE/clear-ratelimit.sh
  playwright-cli -s=$SESSION open http://127.0.0.1:3000/sign-in >/dev/null 2>&1
  playwright-cli -s=$SESSION run-code "$(cat $BASE/login-root.js)" > /tmp/failed-login-${name}.out 2>&1
  playwright-cli -s=$SESSION run-code "$(cat $F)" > /tmp/final-rc-${name}.out 2>&1
  python3 - "$name" <<'PY'
import re,json,sys
name=sys.argv[1]
s=open(f'/tmp/final-rc-{name}.out',encoding='utf-8').read()
m=re.search(r'### Result\n(.*?)\n### Ran',s,re.S)
if not m: print('PAGE',name,'NO RESULT',s[:100],flush=True)
else:
    d=json.loads(m.group(1))
    json.dump(d,open(f'/Users/lincolnhu/uter/reports/uter-full-uat-20261208/final-results/{name}.json','w',encoding='utf-8'),ensure_ascii=False,indent=2)
    print(f'PAGE {name} {d.get("id","?"):22} tested={d.get("tested",0)}',flush=True)
PY
  playwright-cli -s=$SESSION close >/dev/null 2>&1
done < $BASE/failed-login-pages.txt
echo "FAILED_PAGES_DONE"
