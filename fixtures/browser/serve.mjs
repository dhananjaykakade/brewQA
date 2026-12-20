/**
 * Serve the practice pages on this computer at port 4173. For example, start this file with the
 * argument buggy to demonstrate a greeting failure and a receipt color change.
 *
 * @see https://nodejs.org/api/
 */

import { createServer } from 'node:http';
import { readFileSync } from 'node:fs';

/** Choose clean by default. Only the two known versions can select a script folder. */
const mode = process.argv[2] ?? 'clean';
if (!['clean', 'buggy'].includes(mode)) throw new Error('Use clean or buggy');
/**
 * Keep the greeting page identical across both versions so only the script changes its answer.
 */
const html = readFileSync(new URL('./index.html', import.meta.url));
/** Read the version selected at startup and serve it at the same script address. */
const script = readFileSync(new URL('./' + mode + '/greeting.js', import.meta.url));
/**
 * Map the reviewed journey addresses to their practice pages. Other paths cannot choose files on
 * disk.
 */
const pages = new Map(
  ['/menu', '/options', '/tasting'].map((path) => [
    path,
    readFileSync(new URL('.' + path + '.html', import.meta.url)),
  ]),
);
// Both variants return 200. Only the buggy version rejects a drink with milk.
if (mode === 'buggy')
  pages.set(
    '/options',
    pages.get('/options').toString().replace('data-sold-out="false"', 'data-sold-out="true"'),
  );
/**
 * Load the sample receipt and change its accent in buggy mode so the visual check has a known
 * difference.
 */
const receipt = readFileSync(new URL('./receipt.html', import.meta.url), 'utf8');
pages.set('/receipt', mode === 'buggy' ? receipt.replaceAll('#21483b', '#912d31') : receipt);
createServer((req, res) => {
  if (req.method === 'GET' && req.url === '/') {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' }).end(html);
  } else if (req.method === 'GET' && pages.has(req.url)) {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' }).end(pages.get(req.url));
  } else if (req.method === 'GET' && req.url === '/greeting.js') {
    res.writeHead(200, { 'Content-Type': 'text/javascript' }).end(script);
  } else {
    res.writeHead(404).end();
  }
}).listen(4173, '127.0.0.1', () =>
  console.info('BrewQA ' + mode + ' fixture on http://127.0.0.1:4173'),
);
