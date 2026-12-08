#!/bin/bash
cd /Users/lincolnhu/uter
for B in 1 2 3 4 5 6; do
  ./reports/uter-full-uat-20261208/clear-ratelimit.sh
  playwright-cli goto http://127.0.0.1:3000/dashboard/overview >/dev/null 2>&1
  sleep 1
  playwright-cli run-code "$(cat reports/uter-full-uat-20261208/recheck-batch${B}.js)" > /tmp/uat-recheck${B}.out 2>&1
  python3 - "$B" <<'PY'
import re,json,sys
from collections import Counter
b=sys.argv[1]; s=open(f'/tmp/uat-recheck{b}.out',encoding='utf-8').read()
m=re.search(r'### Result\n(.*?)\n### Ran',s,re.S)
if not m: print('RECHECK',b,'NO RESULT',s[:300],flush=True); raise SystemExit(0)
d=json.loads(m.group(1))
json.dump(d,open(f'/Users/lincolnhu/uter/reports/uter-full-uat-20261208/recheck-result-{b}.json','w',encoding='utf-8'),ensure_ascii=False,indent=2)
for p in d:
    c=Counter(r['result'] for r in p['results'])
    print(f"RC{b} {p['id']:22} tested={p['tested']:3} err={c.get('ERROR',0)} failed={c.get('CLICK_FAILED',0)}",flush=True)
PY
done
echo "RECHECK_ALL_DONE"
