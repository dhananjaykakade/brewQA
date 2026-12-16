import { mkdir, readFile, writeFile } from 'node:fs/promises';

// Compile a data file into the module the app loads in production.
const { blends } = JSON.parse(await readFile('menu.json', 'utf8'));
if (
  !Array.isArray(blends) ||
  !blends.length ||
  !blends.every((item) => typeof item === 'string' && /^[a-z]{1,24}$/.test(item))
)
  throw new Error('Invalid menu');
await mkdir('.brewqa', { recursive: true, mode: 0o700 });
await writeFile('.brewqa/menu.mjs', 'export default ' + JSON.stringify(blends) + ';\n', {
  mode: 0o600,
});
