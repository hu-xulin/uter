#!/bin/bash
cd /Users/lincolnhu/uter
BASE=reports/uter-full-uat-20261208
for B in 1 2 3; do
  ./$BASE/clear-ratelimit.sh
  playwright-cli goto http://127.0.0.1:3000/dashboard/overview >/dev/null 2>&1
  sleep 2
  playwright-cli run-code "$(cat $BASE/fn-batch${B}.js)" > /tmp/fn-batch${B}.out 2>&1
  python3 - "$B" <<'PY'
import re,json,sys
b=sys.argv[1];s=open(f'/tmp/fn-batch{b}.out',encoding='utf-8').read()
m=re.search(r'### Result\n(.*?)\n### Ran',s,re.S)
if not m: print('FN',b,'NO RESULT',s[:200],flush=True);raise SystemExit(0)
d=json.loads(m.group(1))
json.dump(d,open(f'/Users/lincolnhu/uter/reports/uter-full-uat-20261208/fn-result-{b}.json','w',encoding='utf-8'),ensure_ascii=False,indent=2)
for p in d: print(f"FN{b} {p['id']:20} tested={p.get('tested',0):3} status={p.get('status')}",flush=True)
PY
done
echo "FN_DONE"
