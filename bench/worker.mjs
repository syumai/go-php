import { readFileSync } from 'node:fs';
import { run } from '../../php-wasm/wasi.mjs';

const source = readFileSync(0, 'utf8');
const batch = Number(process.argv[3] || 0);
let start;
for (let i = 0; i <= batch; i++) {
  if (i === 1) start = process.hrtime.bigint();
  const result = run(source);
  if (result.status || result.stderr) throw new Error(result.stderr || 'PHP failed');
  process.stdout.write(result.stdout);
}
if (batch) console.error(String(process.hrtime.bigint() - start));
