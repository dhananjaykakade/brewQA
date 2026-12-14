const forbiddenPath =
  /(?:^|\/)(?:\.env(?!\.example$)(?:\..*)?|\.brewqa|id_(?:rsa|dsa|ed25519)|[^/]+\.(?:key|p12|pfx|pem))(?:\/|$)/i;
const patterns = [
  /-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----/,
  /\b(?:gh[pousr]_[a-zA-Z0-9]{36,}|github_pat_[a-zA-Z0-9_]{60,}|AKIA[A-Z0-9]{16}|sk_live_[a-zA-Z0-9]{16,})\b/,
  /\b(?:password|api[_-]?key|client[_-]?secret|access[_-]?token)\s*["']?\s*[:=]\s*["'][^\s"']{12,}["']/i,
];

export function suspicious(path, content) {
  return forbiddenPath.test(path) || patterns.some((pattern) => pattern.test(content));
}
