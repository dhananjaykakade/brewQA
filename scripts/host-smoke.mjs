/**
 * An optional smoke test checks whether a locally installed assistant can find the intended
 * BrewQA server. A successful process exit alone cannot prove the connection works.
 *
 * @see https://code.claude.com/docs/en/mcp
 * @see https://cursor.com/docs/context/mcp
 * @see https://geminicli.com/docs/tools/mcp-server/
 */

// Optional native MCP checks. Never grant trust in a caller-supplied project.
import { delimiter, dirname, join } from 'node:path';
import { mkdirSync, mkdtempSync, realpathSync, renameSync, rmSync, writeFileSync } from 'node:fs';
import { configure } from '../plugins/configure.mjs';
import { pathToFileURL } from 'node:url';
import { spawnSync } from 'node:child_process';
import { tmpdir } from 'node:os';

/**
 * Give the client a temporary home and a narrow set of environment settings so the user's usual
 * configuration stays separate.
 */
function environment(home) {
  const paths = [dirname(process.execPath)];
  const env = {
    HOME: home,
    USERPROFILE: home,
    APPDATA: home,
    LOCALAPPDATA: home,
    XDG_CONFIG_HOME: home,
    TEMP: home,
    TMP: home,
    TMPDIR: home,
    CLAUDE_CONFIG_DIR: join(home, '.claude'),
    GEMINI_CLI_HOME: home,
    GROK_HOME: join(home, '.grok'),
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC: '1',
    DISABLE_AUTOUPDATER: '1',
    GEMINI_TELEMETRY_ENABLED: 'false',
    NO_COLOR: '1',
    CI: 'true',
  };
  if (process.platform === 'win32') {
    const { SystemRoot, ProgramFiles, COMSPEC } = process.env;
    Object.assign(env, { SystemRoot, ProgramFiles, COMSPEC });
    paths.push(
      join(SystemRoot, 'System32'),
      join(ProgramFiles, 'Git', 'cmd'),
      join(ProgramFiles, 'Git', 'bin'),
    );
  } else paths.push('/usr/bin', '/bin');
  return { ...env, PATH: paths.join(delimiter) };
}

// Both text clients can exit successfully when their MCP server is offline.
/**
 * Look for the chosen program and project in the client's status reply. A connected server for
 * a different folder cannot pass.
 */
export function matchesStatus(host, phase, output, bin, root) {
  const args = 'mcp --root ' + root;
  const lines = output.split(/\r?\n/).map((line) => line.trim());
  if (host === 'claude') {
    const expected = {
      blocked: /^Status:\s+\W*Pending approval\b/,
      connected: /^Status:\s+\W*Connected$/,
      missing: /^Status:\s+\W*Failed to connect$/,
    };
    return (
      lines.includes('brewqa:') &&
      lines.includes('Type: stdio') &&
      lines.includes('Command: ' + bin) &&
      lines.includes('Args: ' + args) &&
      lines.some((line) => line.startsWith('Scope: Project config')) &&
      lines.filter((line) => line.startsWith('Status:')).length === 1 &&
      lines.some((line) => expected[phase].test(line))
    );
  }
  const target = bin + ' ' + args;
  if (host === 'gemini') {
    const status = { blocked: 'Disabled', connected: 'Connected', missing: 'Disconnected' };
    const entry = 'brewqa: ' + target + ' (stdio) - ' + status[phase];
    const entries = lines
      .map((line) => line.replace(/^[^\w]+\s+/u, ''))
      .filter((line) => line.startsWith('brewqa:'));
    return (
      (phase !== 'blocked' || output.includes('folder is untrusted')) &&
      entries.length === 1 &&
      entries[0] === entry
    );
  }
  if (host !== 'cursor') return false;
  const { servers } = JSON.parse(output);
  const expected = {
    blocked: 'folder untrusted',
    connected: 'handshake OK',
    missing: 'handshake failed',
  };
  const server = servers?.[0];
  return (
    Array.isArray(servers) &&
    servers.length === 1 &&
    server?.name === 'brewqa' &&
    server.source === '.cursor/mcp.json' &&
    server.transport === 'stdio' &&
    server.target === target &&
    server.healthy === (phase === 'connected') &&
    Array.isArray(server.checks) &&
    server.checks.some(
      (check) => check.label === expected[phase] && check.passed === server.healthy,
    )
  );
}

/**
 * Require exactly the expected tool names. For example, two copies of one tool cannot make up
 * for a missing retest tool.
 */
export function matchesTools(output) {
  const names = Array.from(output.matchAll(/^- (\S+) \(/gm), (match) => match[1]).sort();
  const expected = [
    'cancel',
    'discover',
    'doctor',
    'draft',
    'failures',
    'plan',
    'report',
    'retest',
    'run',
    'status',
  ];
  return (
    names.length === expected.length && expected.every((name, i) => names[i] === 'brewqa_' + name)
  );
}

/**
 * Prepare temporary settings for the specified client, check its connection and clean up the
 * test directory.
 */
function smoke([host, client, executable, ...extra]) {
  if (!['claude', 'gemini', 'cursor'].includes(host) || !client || !executable || extra.length) {
    throw new Error(
      'Usage: node scripts/host-smoke.mjs claude|gemini|cursor HOST_BINARY BREWQA_BINARY',
    );
  }
  const program = realpathSync(client);
  const bin = realpathSync(executable);
  const bundle = host === 'gemini' && program.endsWith('.js');
  const temp = realpathSync(mkdtempSync(join(tmpdir(), 'brewqa-host-')));
  const home = join(temp, 'home');
  const root = join(temp, 'project with spaces');
  const out = join(temp, 'generated');
  const cwd = join(out, host);
  let stage = 'setup';
  try {
    const env = environment(home);
    /**
     * Run a specific client command under a deadline and verify its exit code before examining
     * its output.
     */
    function invoke(args, status = 0) {
      const result = spawnSync(
        bundle ? process.execPath : program,
        bundle ? [program, ...args] : args,
        {
          cwd,
          env,
          windowsHide: true,
          encoding: 'utf8',
          timeout: 20000,
          maxBuffer: 256 * 1024,
          stdio: ['ignore', 'pipe', 'pipe'],
        },
      );
      if (result.error || result.status !== status) throw new Error('Unexpected client exit');
      return result.stdout + '\n' + result.stderr;
    }
    mkdirSync(env.CLAUDE_CONFIG_DIR, { recursive: true });
    mkdirSync(root);
    writeFileSync(join(root, 'package.json'), '{"dependencies":{"vite":"7"}}');
    writeFileSync(join(root, 'index.html'), '<title>Fixture</title>');
    configure(['--root', root, '--bin', bin, '--out', out]);
    stage = 'version';
    const version = invoke(['--version']).match(/^(?:grok )?(\d+\.\d+\.\d+)\b/m)?.[1];
    if (!version) throw new Error('Unknown version');
    for (const phase of ['blocked', 'connected', 'missing']) {
      stage = phase;
      if (phase === 'connected') {
        if (host === 'claude') {
          writeFileSync(
            join(env.CLAUDE_CONFIG_DIR, 'settings.json'),
            JSON.stringify({ enabledMcpjsonServers: ['brewqa'] }),
          );
        }
        if (host === 'gemini') {
          mkdirSync(join(home, '.gemini'), { recursive: true });
          writeFileSync(
            join(home, '.gemini/trustedFolders.json'),
            JSON.stringify({ [cwd]: 'TRUST_FOLDER' }),
          );
        }
      }
      if (phase === 'missing') renameSync(root, join(temp, 'moved'));
      const trust = phase === 'blocked' ? [] : ['--trust'];
      const args = {
        claude: ['mcp', 'get', 'brewqa'],
        gemini: ['mcp', 'list'],
        cursor: [...trust, 'mcp', 'doctor', 'brewqa', '--json'],
      };
      const output = invoke(args[host], host === 'cursor' && phase !== 'connected' ? 1 : 0);
      if (!matchesStatus(host, phase, output, bin, root)) throw new Error('Unexpected MCP status');
      if (host === 'cursor' && phase === 'connected') {
        stage = 'tool inventory';
        if (!matchesTools(invoke(['--trust', 'mcp', 'list-tools', 'brewqa'])))
          throw new Error('Unexpected tools');
      }
    }
    const label = host === 'cursor' ? 'Grok Build terminal (.cursor/mcp.json, ten tools)' : host;
    console.info(label, version, 'passed trust, connection and missing-root checks.');
  } catch {
    // Client output can include private paths, configuration and logs.
    throw new Error(host + ' check failed at ' + stage + '. Client output withheld.');
  } finally {
    rmSync(temp, { recursive: true, force: true, maxRetries: 3 });
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  smoke(process.argv.slice(2));
}
