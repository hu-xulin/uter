/**
 * Single source of truth for bare UAP CLI flag parsing.
 *
 * Extracted so the "unknown bare flag pollutes positional" bug is testable.
 * Explicit flags are enumerated to preserve their historic meaning; any other
 * `--name` becomes a flag instead of leaking into positional (which used to
 * make `test --orchestrated` look like a test-name filter and trigger a FULL
 * serial suite by accident).
 */
export function parseArgv(argv = []) {
  const flags = new Set();
  const options = {};
  const positional = [];
  for (const raw of argv) {
    if (raw === '--json' || raw === '--all' || raw === '--full' || raw === '--final') {
      flags.add(raw.slice(2));
      continue;
    }
    if (raw === '--prune' || raw === '--baseline') {
      flags.add(raw.slice(2));
      continue;
    }
    if (raw === '--real' || raw === '--verify' || raw === '--dry-run' || raw === '--apply') {
      flags.add(raw.slice(2));
      continue;
    }
    if (raw.startsWith('--') && raw.includes('=')) {
      const [k, ...rest] = raw.slice(2).split('=');
      options[k] = rest.join('=');
      continue;
    }
    if (raw.startsWith('--')) {
      flags.add(raw.slice(2));
      continue;
    }
    positional.push(raw);
  }
  return { flags, options, positional };
}
