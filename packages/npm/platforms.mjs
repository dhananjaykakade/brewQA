/**
 * A computer needs a program built for its operating system and processor. This table matches
 * the six combinations the packaging command creates.
 *
 * @see https://nodejs.org/api/
 */

/**
 * Pair Linux, macOS and Windows with x64 and arm64. Windows program names also need the .exe
 * ending.
 */
export const targets = ['linux', 'darwin', 'win32'].flatMap((platform) =>
  ['x64', 'arm64'].map((arch) => ({
    platform,
    arch,
    name: `@brewqa/${platform}-${arch}`,
    binary: platform === 'win32' ? 'brewqa.exe' : 'brewqa',
  })),
);

/**
 * Look up one exact match. If none exists, report an unsupported platform before starting a
 * test.
 */
export function platformFor(platform, arch) {
  const target = targets.find((item) => item.platform === platform && item.arch === arch);
  if (!target) {
    throw new Error('Unsupported platform. Use Linux, macOS or Windows on x64 or arm64.');
  }
  return target;
}
