import { copyFileSync, mkdirSync, realpathSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { parseArgs } from 'node:util';

const template = fileURLToPath(new URL('./codex/', import.meta.url));
const string = { type: 'string' };

// Generate a reviewable directory. Never modify an existing host configuration
// or grant execution by inferring the target or digest from a project file.
export function configure(args) {
  const { values: v, tokens } = parseArgs({
    args,
    tokens: true,
    options: {
      root: string,
      bin: string,
      out: string,
      approve: string,
      target: string,
      browser: string,
      'allow-save': { type: 'boolean' },
      'allow-screenshots': { type: 'boolean' },
      'allow-build': { type: 'boolean' },
      'allow-start': { type: 'boolean' },
      'allow-auth': { type: 'boolean' },
      'allow-write': { type: 'boolean' },
    },
  });
  // parseArgs otherwise lets a later value silently replace the reviewed one.
  const seen = new Set();
  for (const token of tokens) {
    if (token.kind !== 'option') continue;
    if (seen.has(token.name)) throw new Error('Duplicate option --' + token.name);
    seen.add(token.name);
  }
  if (!v.root || !v.bin || !v.out)
    throw new Error('Supply --root DIR --bin EXECUTABLE --out NEW_DIRECTORY');
  const root = realpathSync(v.root);
  const command = realpathSync(v.bin);
  if (!statSync(root).isDirectory() || !statSync(command).isFile())
    throw new Error('Invalid workspace or executable');
  const serverArgs = ['mcp', '--root', root];
  const grants = [
    'allow-build',
    'allow-start',
    'allow-auth',
    'allow-write',
    'allow-save',
    'allow-screenshots',
  ].filter((key) => v[key]);
  if (
    v.target !== undefined ||
    v.approve !== undefined ||
    v.browser !== undefined ||
    grants.length > 0
  ) {
    const target = /^http:\/\/(?:localhost|127\.0\.0\.1|\[::1\]):([1-9][0-9]{0,4})\/?$/.exec(
      v.target ?? '',
    );
    if (!target || Number(target[1]) > 65535 || !/^[a-f0-9]{64}$/.test(v.approve ?? ''))
      throw new Error('Supply a reviewed SHA-256 and exact loopback origin');
    serverArgs.push('--target', v.target, '--approve', v.approve);
    if (v.browser !== undefined) {
      if (!['chrome', 'chromium', 'edge'].includes(v.browser))
        throw new Error('Unsupported browser');
      serverArgs.push('--browser', v.browser);
    }
    if (v['allow-screenshots'] && (!v['allow-save'] || !v.browser))
      throw new Error('Screenshots require --browser and --allow-save');
    for (const key of grants) serverArgs.push('--' + key);
    if (v['allow-build'] || v['allow-start']) serverArgs.push('--node', process.execPath);
  }
  const out = resolve(v.out);
  mkdirSync(out, { mode: 0o700 });
  function location(name) {
    const file = join(out, name);
    mkdirSync(dirname(file), { recursive: true, mode: 0o700 });
    return file;
  }
  function config(name, extra = {}) {
    const server = { command, args: serverArgs, ...extra };
    writeFileSync(
      location(name),
      JSON.stringify({ mcpServers: { brewqa: server } }, null, 2) + '\n',
      { flag: 'wx', mode: 0o600 },
    );
  }
  config('claude/.mcp.json', { type: 'stdio' });
  config('cursor/.cursor/mcp.json', { type: 'stdio' });
  config('gemini/.gemini/settings.json', { trust: false, timeout: 45000 });
  config('codex/plugins/brewqa/.mcp.json');
  copyFileSync(
    join(template, 'marketplace.json'),
    location('codex/.agents/plugins/marketplace.json'),
  );
  for (const file of ['.codex-plugin/plugin.json', 'skills/test-with-brewqa/SKILL.md']) {
    copyFileSync(join(template, file), location('codex/plugins/brewqa/' + file));
  }
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  configure(process.argv.slice(2));
  console.info(
    'Generated a Codex marketplace and project settings for Claude Code, Cursor and Gemini CLI. Review them before enabling.',
  );
}
