// Copies the Monaco editor runtime into public/monaco so the editor is served from our own
// origin instead of a CDN. Runs before dev and build; fails loudly if the package is missing.
import { cpSync, existsSync, mkdirSync, rmSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const src = join(root, 'node_modules', 'monaco-editor', 'min', 'vs');
const dest = join(root, 'public', 'monaco', 'vs');

if (!existsSync(src)) {
  console.error('monaco-editor is not installed. Run `npm install` first.');
  process.exit(1);
}
rmSync(dest, { recursive: true, force: true });
mkdirSync(dest, { recursive: true });
for (const part of ['loader.js', 'editor', 'base']) {
  cpSync(join(src, part), join(dest, part), { recursive: true });
}
console.log('Monaco copied to public/monaco/vs');
