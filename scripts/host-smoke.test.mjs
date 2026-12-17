import { matchesStatus, matchesTools } from './host-smoke.mjs';
import assert from 'node:assert/strict';
import { test } from 'node:test';

const bin = '/bin/brewqa';
const root = '/app with spaces';
const target = bin + ' mcp --root ' + root;

test('Claude needs a connected project server with the exact inspection command', () => {
  const output = [
    'brewqa:',
    '  Scope: Project config (shared via .mcp.json)',
    '  Status: √ Connected',
    '  Type: stdio',
    '  Command: ' + bin,
    '  Args: mcp --root ' + root,
  ].join('\r\n');
  const connected = (text) => matchesStatus('claude', 'connected', text, bin, root);
  assert.ok(connected(output));
  assert.ok(!connected(output.replace('Connected', 'Failed to connect')));
  assert.ok(!connected(output.replace('Project config', 'User config')));
  assert.ok(!connected(output + ' --allow-save'));
  assert.ok(!connected(output + '\nStatus: Pending approval'));
});

test('Gemini cannot substitute another connected server or an unrelated disabled state', () => {
  const entry = 'brewqa: ' + target + ' (stdio) - ';
  const check = (phase, text) => matchesStatus('gemini', phase, text, bin, root);
  assert.ok(check('connected', '✓ ' + entry + 'Connected'));
  assert.ok(!check('connected', '✓ ' + entry + 'Connected\n✗ ' + entry + 'Disconnected'));
  assert.ok(
    !check('connected', '✗ ' + entry + 'Disconnected\n✓ other: ' + target + ' (stdio) - Connected'),
  );
  assert.ok(!check('blocked', '○ ' + entry + 'Disabled'));
  assert.ok(check('blocked', 'This folder is untrusted.\n○ ' + entry + 'Disabled'));
});

test('Cursor compatibility requires the project source and a successful stdio handshake', () => {
  const server = {
    name: 'brewqa',
    source: '.cursor/mcp.json',
    transport: 'stdio',
    target,
    healthy: true,
    checks: [{ label: 'handshake OK', passed: true }],
  };
  const check = (changes) =>
    matchesStatus(
      'cursor',
      'connected',
      JSON.stringify({ servers: [{ ...server, ...changes }] }),
      bin,
      root,
    );
  assert.ok(check({}));
  assert.ok(!check({ source: '~/.cursor/mcp.json' }));
  assert.ok(!check({ target: target + '2' }));
  assert.ok(!check({ checks: [{ label: 'server started', passed: true }] }));
  assert.ok(!check({ healthy: false }));
});

test('The native tool list must contain each BrewQA tool exactly once', () => {
  const list = 'run doctor draft cancel discover status failures retest plan report'
    .split(' ')
    .map((name) => '- brewqa_' + name + ' ()')
    .join('\n');
  assert.ok(matchesTools(list));
  assert.ok(!matchesTools(list.replace('retest', 'run')));
  assert.ok(!matchesTools(list + '\n- other ()'));
});
