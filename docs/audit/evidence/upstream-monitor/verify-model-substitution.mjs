/*
逐渠道直连 xxapi.ai，核对「请求模型」与「上游返回模型」是否一致。
用于判定监测任务的模型对应关系是否被上游自身替换。
凭据仅从本地数据库读取并在内存中使用，不写入任何输出文件。
*/
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'

const DB = '/Users/lincolnhu/uter/one-api.db'
const OUT = path.join(
  '/Users/lincolnhu/uter/docs/audit/evidence/upstream-monitor',
  'XXAPI-MODEL-SUBSTITUTION.json'
)
const CONCURRENCY = 4
const TIMEOUT_MS = 60_000

const channels = JSON.parse(
  execFileSync(
    'sqlite3',
    [
      '-readonly',
      '-json',
      DB,
      "SELECT id,name,key,models FROM channels WHERE base_url LIKE '%xxapi%' ORDER BY id;",
    ],
    { encoding: 'utf8' }
  )
)

const tasks = []
for (const ch of channels) {
  const models = ch.models
    .split(',')
    .map((m) => m.trim())
    .filter(Boolean)
  for (const model of models) {
    tasks.push({ channel_id: ch.id, channel_name: ch.name, key: ch.key, model })
  }
}

const results = new Array(tasks.length)
let cursor = 0
async function worker() {
  while (cursor < tasks.length) {
    const index = cursor++
    const task = tasks[index]
    const key = task.key.startsWith('sk-') ? task.key : 'sk-' + task.key
    const started = Date.now()
    let row = {
      channel_id: task.channel_id,
      channel_name: task.channel_name,
      requested_model: task.model,
    }
    try {
      const controller = new AbortController()
      const timer = setTimeout(() => controller.abort(), TIMEOUT_MS)
      const response = await fetch('https://xxapi.ai/v1/chat/completions', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer ' + key,
        },
        body: JSON.stringify({
          model: task.model,
          messages: [{ role: 'user', content: '1+1=' }],
          max_tokens: 16,
          temperature: 0,
        }),
        signal: controller.signal,
      })
      clearTimeout(timer)
      const body = await response.json().catch(() => ({}))
      row.status = response.status
      row.returned_model = body.model ?? null
      row.answer = body.choices?.[0]?.message?.content ?? null
      row.error = body.error?.message ?? null
    } catch (error) {
      row.status = 0
      row.error = error.name === 'AbortError' ? 'timeout' : String(error.message ?? error)
    }
    row.duration_ms = Date.now() - started
    row.model_matches = row.returned_model === task.model
    results[index] = row
    process.stdout.write(
      `[${
        results.filter(Boolean).length
      }/${tasks.length}] ${task.channel_name} ${task.model} -> ${row.returned_model ?? row.error}\n`
    )
  }
}

await Promise.all(Array.from({ length: CONCURRENCY }, () => worker()))

const byChannel = {}
for (const row of results) {
  const bucket = (byChannel[row.channel_name] ??= {
    channel_id: row.channel_id,
    total: 0,
    matched: 0,
    substituted: [],
    errors: [],
  })
  bucket.total++
  if (row.model_matches) bucket.matched++
  else if (row.returned_model) {
    bucket.substituted.push({
      requested: row.requested_model,
      returned: row.returned_model,
    })
  } else {
    bucket.errors.push({
      requested: row.requested_model,
      status: row.status,
      error: row.error,
    })
  }
}

const report = {
  generated_at: new Date().toISOString(),
  upstream: 'https://xxapi.ai',
  method: 'direct call with each channel own key (no Uter gateway)',
  prompt: '1+1=',
  max_tokens: 16,
  totals: {
    channels: channels.length,
    models: results.length,
    matched: results.filter((r) => r.model_matches).length,
    substituted: results.filter((r) => r.returned_model && !r.model_matches).length,
    errors: results.filter((r) => !r.returned_model && r.status !== 200).length,
  },
  by_channel: byChannel,
  rows: results,
}
fs.writeFileSync(OUT, JSON.stringify(report, null, 2) + '\n')
console.log('\nSUMMARY', JSON.stringify(report.totals))
console.log('OUT', OUT)
