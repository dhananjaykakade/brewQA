import { createHash, randomBytes } from 'node:crypto';
import blends from './.brewqa/menu.mjs';
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';

const { HOST, PORT } = process.env;
if (!['127.0.0.1', '::1'].includes(HOST) || !Number.isInteger(Number(PORT)) || Number(PORT) < 1)
  throw new Error('Loopback required');
if (process.env.BREWQA_TEST_USER || process.env.BREWQA_TEST_PASSWORD || process.env.NODE_OPTIONS)
  throw new Error('Unexpected environment');
const identity = await readFile('.brewqa/identity', 'utf8');
let sid;
const server = createServer(async (req, res) => {
  function reply(status, body) {
    res.writeHead(status, {
      'Content-Type': 'application/json; charset=utf-8',
      'X-Fixture': 'menu',
    });
    res.end(JSON.stringify(body));
  }
  const route = req.method + ' ' + req.url;
  if (route === 'GET /ready') return reply(200, { ready: true });
  let data = {};
  try {
    let text = '';
    req.setEncoding('utf8');
    for await (const chunk of req) {
      text += chunk;
      if (text.length > 8192) return reply(413, {});
    }
    if (text) data = JSON.parse(text);
    if (!data || typeof data !== 'object') return reply(400, {});
  } catch {
    return reply(400, {});
  }
  if (route === 'POST /login') {
    const actual = createHash('sha256')
      .update(JSON.stringify([data.username, data.password]))
      .digest('hex');
    if (actual !== identity) return reply(401, {});
    sid = randomBytes(24).toString('hex');
    res.setHeader('Set-Cookie', 'sid=' + sid + '; Path=/; HttpOnly; SameSite=Strict');
    return reply(200, { signedIn: true });
  }
  if (!sid || req.headers.cookie !== 'sid=' + sid) return reply(401, { signedIn: false });
  if (route === 'POST /logout') {
    sid = undefined;
    res.setHeader('Set-Cookie', 'sid=; Path=/; Max-Age=0; HttpOnly; SameSite=Strict');
    return reply(200, { signedIn: false });
  }
  if (route === 'PATCH /menu' && blends.includes(data.blend)) {
    blends.splice(blends.indexOf(data.blend), 1);
    blends.unshift(data.blend);
    return reply(200, { menu: { blends, count: blends.length } });
  }
  if (route === 'GET /menu') return reply(200, { menu: { blends, count: blends.length } });
  return reply(404, {});
});
server.listen(Number(PORT), HOST);
