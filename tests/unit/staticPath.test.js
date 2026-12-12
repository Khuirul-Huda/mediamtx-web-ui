import { test } from 'node:test';
import assert from 'node:assert/strict';
import path from 'node:path';
import { resolveStaticPath } from '../../dev/staticServer.js';

const root = path.resolve('/srv/app');
const inRoot = (...parts) => path.join(root, ...parts);

test('maps the site root to index.html', () => {
    assert.equal(resolveStaticPath(root, '/'), inRoot('index.html'));
});

test('maps nested URLs to files below the root', () => {
    assert.equal(resolveStaticPath(root, '/js/services/playerService.js'), inRoot('js', 'services', 'playerService.js'));
});

test('decodes percent-escapes before resolving', () => {
    assert.equal(resolveStaticPath(root, '/my%20file.txt'), inRoot('my file.txt'));
});

test('keeps file names that merely contain two dots', () => {
    assert.equal(resolveStaticPath(root, '/a..b.txt'), inRoot('a..b.txt'));
});

test('rejects parent-directory traversal in every spelling', () => {
    for (const url of ['/../secret', '/js/../../secret', '/%2e%2e/secret', '/..%2fsecret', '/js/%2e%2e/%2e%2e/secret']) {
        assert.equal(resolveStaticPath(root, url), null, url);
    }
});

test('rejects sibling directories that share the root as a string prefix', () => {
    // Regression: the old check was resolved.startsWith(root), which accepted /srv/app-secret/x for root /srv/app.
    assert.equal(resolveStaticPath(root, '/../app-secret/x'), null);
});

test('maps files below a Windows root', () => {
    assert.equal(resolveStaticPath('C:\\srv\\app', '/js/main.js', path.win32), 'C:\\srv\\app\\js\\main.js');
});

test('rejects backslash traversal, which Windows treats as a separator but URLs do not', () => {
    // "foo\..\..\secret" is one URL path segment that does not start with a dot, so only the
    // containment check can catch it once Windows resolves the backslashes.
    for (const url of ['/foo%5C..%5C..%5Csecret', '/foo%5C..%5C..%5Capp-secret%5Cx']) {
        assert.equal(resolveStaticPath('C:\\srv\\app', url, path.win32), null, url);
    }
});

test('rejects NUL bytes and malformed percent-escapes without throwing', () => {
    assert.equal(resolveStaticPath(root, '/index.html%00.png'), null);
    assert.equal(resolveStaticPath(root, '/%E0%A4%A'), null);
});

test('never serves dotfiles, dot-directories or node_modules', () => {
    for (const url of ['/.git/config', '/.env', '/js/.hidden', '/node_modules/@playwright/test/index.js']) {
        assert.equal(resolveStaticPath(root, url), null, url);
    }
});
