#!/usr/bin/env node
import { classifyFile } from './file-classifier.mjs';

const args = process.argv.slice(2);
const separator = args.indexOf('--');
const paths = separator >= 0 ? args.slice(separator + 1) : args;

if (paths.length === 0) {
  process.stderr.write('classify-paths: no paths provided\n');
  process.exit(2);
}

let blocked = 0;
for (const filePath of paths) {
  const result = classifyFile(filePath);
  process.stdout.write(`${filePath}\t${result.category}\t${result.rule_id}\t${result.reason}\n`);
  if (result.category === 'B' || result.category === 'E') blocked += 1;
}

process.exit(blocked > 0 ? 1 : 0);
