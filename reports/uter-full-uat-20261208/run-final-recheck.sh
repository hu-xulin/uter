#!/bin/bash
cd /Users/lincolnhu/uter
BASE=reports/uter-full-uat-20261208
COUNT=$(ls $BASE/single/page-*.js | wc -l | tr -d ' ')
echo "单页补测总数: $COUNT"
mkdir -p $BASE/final-results
for n in $(seq 0 $((COUNT-1))); do
  i=$(printf "%03d" "$n")
  F="$BASE/single/page-${i}.js"
  [ -f "$F" ] || continue
  SESSION="pg${i}"
  ./$BASE/clear-ratelimit.sh
  playwright-cli -s=$SESSION open http://127.0.0.1:3000/sign-in >/dev/null 2>&1
  playwright-cli -s=$SESSION run-code "$(cat $BASE/login-root.js)" >/dev/null 2>&1
  playwright-cli -s=$SESSION run-code "$(cat $F)" > /tmp/final-rc-${i}.out 2>&1
  python3 - "$i" <<'PY'
import re,json,sys
i=sys.argv[1]
s=open(f'/tmp/final-rc-{i}.out',encoding='utf-8').read()
m=re.search(r'### Result\n(.*?)\n### Ran',s,re.S)
if not m:
    print('PAGE',i,'NO RESULT',s[:150],flush=True)
else:
    d=json.loads(m.group(1))
    json.dump(d,open(f'/Users/lincolnhu/uter/reports/uter-full-uat-20261208/final-results/page-{i}.json','w',encoding='utf-8'),ensure_ascii=False,indent=2)
    print(f'PAGE {i} {d.get("id","?"):22} status={d.get("status")} tested={d.get("tested",0)}',flush=True)
PY
  playwright-cli -s=$SESSION close >/dev/null 2>&1
done
echo "FINAL_RECHECK_DONE"
