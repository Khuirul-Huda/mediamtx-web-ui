// Minimal static file server for local development and the end-to-end tests.
import http from 'node:http';
import { createReadStream } from 'node:fs';
import { stat } from 'node:fs/promises';
import path from 'node:path';
import { listen, shutdown } from './serverLifecycle.js';

const MIME_TYPES = {
    '.html': 'text/html; charset=utf-8',
    '.js': 'text/javascript; charset=utf-8',
    '.css': 'text/css; charset=utf-8',
    '.json': 'application/json; charset=utf-8',
    '.png': 'image/png',
    '.jpg': 'image/jpeg',
    '.jpeg': 'image/jpeg',
    '.svg': 'image/svg+xml',
    '.ico': 'image/x-icon',
    '.mp4': 'video/mp4',
    '.webm': 'video/webm',
    '.wasm': 'application/wasm',
    '.xml': 'application/xml; charset=utf-8',
    '.txt': 'text/plain; charset=utf-8',
};

// Dotfiles and dot-directories (.git, .env, ...) and dependencies are never served.
const HIDDEN_SEGMENT = /^(\.|node_modules$)/;

/**
 * Maps a URL pathname to an absolute file path below `root`, or returns null when the request
 * must be refused (traversal, hidden files, NUL bytes, malformed escapes).
 */
export function resolveStaticPath(root, urlPathname) {
    let decoded;
    try {
        decoded = decodeURIComponent(urlPathname);
    } catch {
        return null;
    }
    if (decoded.includes('\0')) return null;

    const segments = decoded.split('/').filter(Boolean);
    if (segments.some((segment) => HIDDEN_SEGMENT.test(segment))) return null;

    const resolved = path.resolve(root, ...(segments.length > 0 ? segments : ['index.html']));
    const fromRoot = path.relative(root, resolved);
    const escapesRoot = fromRoot === '..' || fromRoot.startsWith(`..${path.sep}`) || path.isAbsolute(fromRoot);
    return escapesRoot ? null : resolved;
}

export function createStaticServer({ root, host = '127.0.0.1', port = 0 }) {
    const server = http.createServer((request, response) => {
        serve(root, request, response).catch(() => reply(response, 500, 'Internal Server Error'));
    });
    return {
        start: () => listen(server, { host, port }),
        close: () => shutdown(server),
    };
}

async function serve(root, request, response) {
    if (request.method !== 'GET' && request.method !== 'HEAD') return reply(response, 405, 'Method Not Allowed');

    let pathname;
    try {
        ({ pathname } = new URL(request.url, 'http://localhost'));
    } catch {
        return reply(response, 400, 'Bad Request');
    }

    const resolved = resolveStaticPath(root, pathname);
    if (!resolved) return reply(response, 403, 'Forbidden');

    const located = await locate(resolved);
    if (located.status === 404) return reply(response, 404, 'Not Found');
    if (located.status === 403) return reply(response, 403, 'Directory access is forbidden');

    response.writeHead(200, { 'Content-Type': contentType(located.file), 'Cache-Control': 'no-store' });
    if (request.method === 'HEAD') return response.end();
    createReadStream(located.file)
        .on('error', () => response.destroy())
        .pipe(response);
}

/** A file is served as is; a directory is served through its index.html when it has one. */
async function locate(resolved) {
    const info = await statOrNull(resolved);
    if (!info) return { status: 404 };
    if (info.isFile()) return { status: 200, file: resolved };

    const index = path.join(resolved, 'index.html');
    return (await statOrNull(index))?.isFile() ? { status: 200, file: index } : { status: 403 };
}

const statOrNull = (target) => stat(target).catch(() => null);

const contentType = (file) => MIME_TYPES[path.extname(file).toLowerCase()] ?? 'application/octet-stream';

function reply(response, status, text) {
    response.writeHead(status, { 'Content-Type': 'text/plain; charset=utf-8' });
    response.end(text);
}
