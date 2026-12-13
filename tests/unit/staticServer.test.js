import { test, before, after } from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';
import { mkdtemp, mkdir, writeFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { createStaticServer } from '../../dev/staticServer.js';

let sandbox;
let server;
let baseUrl;

before(async () => {
    sandbox = await mkdtemp(path.join(tmpdir(), 'static-server-'));
    const root = path.join(sandbox, 'site');
    await mkdir(path.join(root, 'js'), { recursive: true });
    await mkdir(path.join(root, 'empty'));
    await writeFile(path.join(root, 'index.html'), '<h1>home</h1>');
    await writeFile(path.join(root, 'js', 'app.js'), 'export {};');
    await writeFile(path.join(root, '.env'), 'SECRET=1');
    await writeFile(path.join(sandbox, 'outside.txt'), 'outside the site root');

    server = createStaticServer({ root });
    ({ url: baseUrl } = await server.start());
});

after(async () => {
    await server.close();
    await rm(sandbox, { recursive: true, force: true });
});

/** A raw request: unlike fetch(), it sends the path exactly as given (no dot-segment cleanup). */
function rawRequest(requestPath, { method = 'GET', agent } = {}) {
    return new Promise((resolve, reject) => {
        const request = http.request(new URL(baseUrl), { path: requestPath, method, agent }, (response) => {
            const chunks = [];
            response.on('data', (chunk) => chunks.push(chunk));
            response.on('end', () => resolve({ status: response.statusCode, headers: response.headers, body: Buffer.concat(chunks).toString() }));
        });
        request.on('error', reject);
        request.end();
    });
}

test('serves index.html at the root, uncached', async () => {
    const { status, headers, body } = await rawRequest('/');
    assert.equal(status, 200);
    assert.equal(headers['content-type'], 'text/html; charset=utf-8');
    assert.equal(headers['cache-control'], 'no-store');
    assert.equal(body, '<h1>home</h1>');
});

test('serves files with a content type derived from the extension', async () => {
    const { status, headers, body } = await rawRequest('/js/app.js');
    assert.equal(status, 200);
    assert.equal(headers['content-type'], 'text/javascript; charset=utf-8');
    assert.equal(body, 'export {};');
});

test('answers HEAD with the headers only', async () => {
    const { status, headers, body } = await rawRequest('/', { method: 'HEAD' });
    assert.equal(status, 200);
    assert.equal(headers['content-type'], 'text/html; charset=utf-8');
    assert.equal(body, '');
});

test('answers 404 for files that do not exist', async () => {
    assert.equal((await rawRequest('/nope.js')).status, 404);
});

test('refuses to list a directory that has no index.html', async () => {
    assert.equal((await rawRequest('/empty/')).status, 403);
});

test('refuses dotfiles without leaking their content', async () => {
    const { status, body } = await rawRequest('/.env');
    assert.equal(status, 403);
    assert.doesNotMatch(body, /SECRET/);
});

test('never serves files from outside the root, however the dots are spelled', async () => {
    // URL parsing collapses most spellings to "/outside.txt", which does not exist below the root (404).
    // "%2f" survives parsing and reaches the path check, which refuses it (403).
    const expectedStatus = {
        '/../outside.txt': 404,
        '/%2e%2e/outside.txt': 404,
        '/js/../../outside.txt': 404,
        '/..%2foutside.txt': 403,
    };
    for (const [requestPath, status] of Object.entries(expectedStatus)) {
        const response = await rawRequest(requestPath);
        assert.equal(response.status, status, requestPath);
        assert.doesNotMatch(response.body, /outside the site root/, requestPath);
    }
});

test('answers 404 for a path below a regular file', async () => {
    assert.equal((await rawRequest('/index.html/extra')).status, 404);
});

test('answers 400 for a request target that is not a valid URL', async () => {
    assert.equal((await rawRequest('//')).status, 400);
});

test('only answers GET and HEAD', async () => {
    assert.equal((await rawRequest('/', { method: 'POST' })).status, 405);
});

test('close() resolves even while a keep-alive connection is open', { timeout: 2000 }, async () => {
    const temporary = createStaticServer({ root: path.join(sandbox, 'site') });
    const { url } = await temporary.start();
    const agent = new http.Agent({ keepAlive: true });
    await new Promise((resolve, reject) => {
        http.get(url, { agent }, (response) => response.resume().on('end', resolve)).on('error', reject);
    });

    await temporary.close();
    agent.destroy();
});
