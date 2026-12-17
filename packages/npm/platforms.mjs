export const targets = ['linux', 'darwin', 'win32'].flatMap((platform) =>
  ['x64', 'arm64'].map((arch) => ({
    platform,
    arch,
    name: `@brewqa/${platform}-${arch}`,
    binary: platform === 'win32' ? 'brewqa.exe' : 'brewqa',
  })),
);

export function platformFor(platform, arch) {
  const target = targets.find((item) => item.platform === platform && item.arch === arch);
  if (!target) {
    throw new Error('Unsupported platform. Use Linux, macOS or Windows on x64 or arm64.');
  }
  return target;
}
