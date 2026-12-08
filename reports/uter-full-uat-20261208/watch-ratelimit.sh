#!/bin/bash
for i in $(seq 1 180); do
  for k in $(redis-cli -p 6379 --scan --pattern 'rateLimit:v2:*' 2>/dev/null); do
    redis-cli -p 6379 del "$k" >/dev/null 2>&1
  done
  sleep 10
done
