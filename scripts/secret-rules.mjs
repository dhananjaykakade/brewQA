/**
 * These simple warning signs help catch accidental commits of private files. They cannot
 * establish that a project is free of secrets.
 */

/**
 * Flag high-risk file names and local evidence folders. The example environment template is
 * handled separately.
 */
const forbiddenPath =
  /(?:^|\/)(?:\.env(?!\.example$)(?:\..*)?|\.brewqa|id_(?:rsa|dsa|ed25519)|[^/]+\.(?:key|p12|pfx|pem))(?:\/|$)/i;
/** Look for recognizable private key or credential formats in text before committing. */
const patterns = [
  /-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----/,
  /\b(?:gh[pousr]_[a-zA-Z0-9]{36,}|github_pat_[a-zA-Z0-9_]{60,}|AKIA[A-Z0-9]{16}|sk_live_[a-zA-Z0-9]{16,})\b/,
  /\b(?:password|api[_-]?key|client[_-]?secret|access[_-]?token)\s*["']?\s*[:=]\s*["'][^\s"']{12,}["']/i,
];

/**
 * Ask for a review if either the file name or its contents match a warning sign. The caller
 * only needs a yes or no.
 */
export function suspicious(path, content) {
  return forbiddenPath.test(path) || patterns.some((pattern) => pattern.test(content));
}
