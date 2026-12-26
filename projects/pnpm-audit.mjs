/**
 * Convert one saved OSV-Scanner report into local BrewQA evidence. For example,
 * node projects/pnpm-audit.mjs --root /private/check reads only pnpm-lock.yaml
 * and osv.json there. It never invokes a scanner, registry or package script.
 *
 * @see https://google.github.io/osv-scanner/usage/offline-mode/
 * @see https://google.github.io/osv-scanner/usage/scan-source
 * @see https://eemeli.org/yaml/
 */
import { approvedRoot, check, read } from './snapshots.mjs';
import { parse } from 'yaml';
import { pathToFileURL } from 'node:url';

/** Reject extra result channels, such as errors, instead of silently losing findings. */
function only(value, keys) {
  check(
    value &&
      typeof value === 'object' &&
      !Array.isArray(value) &&
      Object.keys(value).every((key) => keys.includes(key)),
    'UNSUPPORTED_REPORT',
  );
}

/**
 * Count an affected version once, at its highest reported score. For example,
 * 5.2 and 9.1 together give one critical version. An empty score stays unrated.
 * @see https://www.first.org/cvss/specification-document
 */
function rating(row) {
  if (!Object.hasOwn(row, 'vulnerabilities') && !Object.hasOwn(row, 'groups')) return;
  const { vulnerabilities, groups } = row;
  check(
    Array.isArray(vulnerabilities) && vulnerabilities.length && Array.isArray(groups),
    'MISSING_GROUPS',
  );
  const remaining = new Set();
  for (const item of vulnerabilities) {
    check(
      typeof item?.id === 'string' && item.id.trim() && !remaining.has(item.id),
      'INVALID_ADVISORY',
    );
    remaining.add(item.id);
  }
  let highest = -1;
  for (const group of groups) {
    check(Array.isArray(group?.ids) && group.ids.length, 'EMPTY_GROUP');
    for (const id of group.ids) check(remaining.delete(id), 'GROUP_MISMATCH');
    const score = group.max_severity;
    if (score === '') continue;
    check(
      typeof score === 'string' && /^(?:[0-9](?:\.\d)?|10(?:\.0)?)$/.test(score),
      'INVALID_SCORE',
    );
    highest = Math.max(highest, Number(score));
  }
  check(!remaining.size, 'GROUP_MISMATCH');
  if (highest >= 9) return 'critical';
  if (highest >= 7) return 'high';
  if (highest >= 4) return 'moderate';
  if (highest > 0) return 'low';
  return highest === 0 ? 'info' : 'unrated';
}

/**
 * Require the report to account for every name and version in one pnpm v9
 * lockfile. For example, two reports with equal totals but different versions
 * fail. Only counts and ratings leave this function.
 */
export function pnpmAudit(root) {
  const dir = approvedRoot(root);
  const lock = parse(read(dir, 'pnpm-lock.yaml', 2 << 20), { maxAliasCount: 0, logLevel: 'error' });
  check(
    lock?.lockfileVersion === '9.0' &&
      lock.packages &&
      typeof lock.packages === 'object' &&
      !Array.isArray(lock.packages),
    'INVALID_LOCKFILE',
  );
  const expected = new Set(Object.keys(lock.packages));
  const packages = expected.size;
  const raw = read(dir, 'osv.json', 8 << 20);
  // JSON.parse enforces JSON syntax. The JSON schema parser also rejects duplicate keys.
  JSON.parse(raw);
  const report = parse(raw, { schema: 'json', maxAliasCount: 0, logLevel: 'error' });
  only(report, ['results', 'experimental_config']);
  check(Array.isArray(report.results) && report.results.length === 1, 'EXPECTED_ONE_LOCKFILE');
  const result = report.results[0];
  only(result, ['source', 'packages']);
  check(
    result.source?.type === 'lockfile' &&
      typeof result.source.path === 'string' &&
      /(?:^|[\\/])pnpm-lock\.yaml$/.test(result.source.path),
    'EXPECTED_PNPM_LOCKFILE',
  );
  check(
    packages && Array.isArray(result.packages) && result.packages.length === packages,
    'INVENTORY_MISMATCH',
  );
  const ratings = [];
  for (const row of result.packages) {
    only(row, ['package', 'dependency_groups', 'groups', 'vulnerabilities']);
    const pkg = row.package;
    check(
      pkg?.ecosystem === 'npm' &&
        typeof pkg.name === 'string' &&
        /^(?:@[^@/]+\/)?[^@/]+$/.test(pkg.name) &&
        typeof pkg.version === 'string' &&
        /^\d+\.\d+\.\d+(?:[+-][\w.+-]+)?$/.test(pkg.version) &&
        expected.delete(pkg.name + '@' + pkg.version),
      'INVENTORY_MISMATCH',
    );
    const level = rating(row);
    if (level) ratings.push(level);
  }
  return { pnpmAuditVersion: 1, packages, affected: ratings.length, ratings: ratings.sort() };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    check(process.argv.length === 4 && process.argv[2] === '--root', 'EXPLICIT_ROOT_REQUIRED');
    console.info(JSON.stringify(pnpmAudit(process.argv[3])));
  } catch (error) {
    // Parser and filesystem errors can contain package names, source text or private paths.
    const reason = /^[A-Z_]+$/.test(error.message) ? error.message : 'CHECK_INPUT_FILES';
    console.error('Could not verify the pnpm audit.', reason);
    process.exitCode = 2;
  }
}
