// Extracts a store-only (uncompressed) ZIP with UTF-8 names, replacing characters that
// Windows forbids in file names. Renames are appended to <outDir>/_renamed.tsv.
// Usage: node unzip-store.mjs <zip> <outDir>
import { readFileSync, writeFileSync, appendFileSync, mkdirSync } from 'node:fs';
import path from 'node:path';

const [zipPath, outDir] = process.argv.slice(2);
const buf = readFileSync(zipPath);
mkdirSync(outDir, { recursive: true });
let eocd = buf.length - 22;
while (eocd >= 0 && buf.readUInt32LE(eocd) !== 0x06054b50) eocd--;
if (eocd < 0) throw new Error('no end of central directory');
const count = buf.readUInt16LE(eocd + 10);
let p = buf.readUInt32LE(eocd + 16);
let written = 0, renamed = 0;
const seenLower = new Map(
  (() => { try { return readFileSync(path.join(outDir, '_names.tsv'), 'utf8').trim().split('\n').filter(Boolean).map((l) => { const [orig, safe] = l.split('\t'); return [safe.toLowerCase(), orig]; }); } catch { return []; } })()
);
process.on('exit', () => writeFileSync(path.join(outDir, '_names.tsv'), [...seenLower].map(([low, orig]) => `${orig}\t${low}`).join('\n') + '\n'));
for (let k = 0; k < count; k++) {
  if (buf.readUInt32LE(p) !== 0x02014b50) throw new Error('bad central header at ' + p);
  const method = buf.readUInt16LE(p + 10);
  const size = buf.readUInt32LE(p + 20);
  const nlen = buf.readUInt16LE(p + 28), xlen = buf.readUInt16LE(p + 30), clen = buf.readUInt16LE(p + 32);
  const local = buf.readUInt32LE(p + 42);
  const name = buf.toString('utf8', p + 46, p + 46 + nlen);
  p += 46 + nlen + xlen + clen;
  if (method !== 0) throw new Error('compressed entry not supported: ' + name);
  const lnlen = buf.readUInt16LE(local + 26), lxlen = buf.readUInt16LE(local + 28);
  const data = buf.subarray(local + 30 + lnlen + lxlen, local + 30 + lnlen + lxlen + size);
  // Keep "/" as a directory separator; sanitise each segment for Windows.
  let safe = name.split('/').map((seg) => seg.replace(/[<>:"\\|?*\x00-\x1f]/g, '_').replace(/[. ]+$/, '_')).join('/');
  const prev = seenLower.get(safe.toLowerCase());
  if (prev !== undefined && prev !== name) {
    const ext = path.extname(safe);
    safe = safe.slice(0, safe.length - ext.length) + '__case2' + ext;
  }
  seenLower.set(safe.toLowerCase(), name);
  if (safe !== name) { appendFileSync(path.join(outDir, '_renamed.tsv'), `${name}\t${safe}\n`); renamed++; }
  mkdirSync(path.dirname(path.join(outDir, safe)), { recursive: true });
  writeFileSync(path.join(outDir, safe), data);
  written++;
}
console.log(`${zipPath}: ${written} written, ${renamed} renamed`);
