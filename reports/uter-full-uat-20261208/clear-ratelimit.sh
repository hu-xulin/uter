#!/bin/bash
for k in $(redis-cli -p 6379 --scan --pattern 'rateLimit:v2:*' 2>/dev/null); do
  redis-cli -p 6379 del "$k" >/dev/null 2>&1
done
