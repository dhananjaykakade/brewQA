import { createServer } from 'node:http';
import { readFileSync } from 'node:fs';

const mode = process.argv[2] ?? 'clean';
if (!['clean', 'buggy'].includes(mode)) throw new Error('Use clean or buggy');
const html = readFileSync(new URL('./index.html', import.meta.url));
const script = readFileSync(new URL('./' + mode + '/greeting.js', import.meta.url));
const pages = new Map(
  ['/menu', '/options'].map((path) => [
    path,
    readFileSync(new URL('.' + path + '.html', import.meta.url)),
  ]),
);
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
