// Minimal static file server for local development and the end-to-end tests.
import http from 'node:http';
import { createReadStream } from 'node:fs';
import { stat } from 'node:fs/promises';
import path from 'node:path';
import { listen, shutdown } from './serverLifecycle.js';
import * as Status from './httpStatus.js';

const LOOPBACK = '127.0.0.1';
const ANY_FREE_PORT = 0;
const INDEX_FILE = 'index.html';
const READ_METHODS = new Set(['GET', 'HEAD']);
const MISSING_PATH_CODES = new Set(['ENOENT', 'ENOTDIR']);
const FALLBACK_CONTENT_TYPE = 'application/octet-stream';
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
 * `pathApi` is the path flavour of the platform that owns `root`; tests pass path.win32.
 */
export function resolveStaticPath(root, urlPathname, pathApi = path) {
    const decoded = decodePathname(urlPathname);
    if (decoded === null || decoded.includes('\0')) return null;

    const segments = decoded.split('/').filter(Boolean);
    if (segments.some(isHiddenSegment)) return null;

    const requested = segments.length > 0 ? segments : [INDEX_FILE];
    const resolved = pathApi.resolve(root, ...requested);
    return isInside(root, resolved, pathApi) ? resolved : null;
}

function decodePathname(pathname) {
    try {
        return decodeURIComponent(pathname);
    } catch (error) {
        if (error instanceof URIError) return null;
        throw error;
    }
}

const isHiddenSegment = (segment) => HIDDEN_SEGMENT.test(segment);

// path.relative, not startsWith(root): "/srv/app-secret" starts with "/srv/app" but is a sibling.
function isInside(root, candidate, pathApi) {
    const fromRoot = pathApi.relative(root, candidate);
    const leavesRoot = fromRoot === '..' || fromRoot.startsWith(`..${pathApi.sep}`) || pathApi.isAbsolute(fromRoot);
    return !leavesRoot;
}

export function createStaticServer({ root, host = LOOPBACK, port = ANY_FREE_PORT }) {
    const server = http.createServer((request, response) => {
        serve(root, request, response).catch((error) => failRequest(response, error));
    });
    return {
        start: () => listen(server, { host, port }),
        close: () => shutdown(server),
    };
}

async function serve(root, request, response) {
    if (!READ_METHODS.has(request.method)) return reply(response, Status.METHOD_NOT_ALLOWED);

    const pathname = pathnameOf(request.url);
    if (pathname === null) return reply(response, Status.BAD_REQUEST);

    const resolved = resolveStaticPath(root, pathname);
    if (resolved === null) return reply(response, Status.FORBIDDEN);

    const { status, file } = await locate(resolved);
    if (status !== Status.OK) return reply(response, status);

    return sendFile(request, response, file);
}

function pathnameOf(requestTarget) {
    try {
        return new URL(requestTarget, 'http://localhost').pathname;
    } catch (error) {
        if (error instanceof TypeError) return null; // new URL() throws a TypeError for an unparsable target
        throw error;
    }
}

/** A file is served as is; a directory is served through its index.html when it has one. */
async function locate(resolved) {
    const info = await statIfPresent(resolved);
    if (info === null) return { status: Status.NOT_FOUND };
    if (info.isFile()) return { status: Status.OK, file: resolved };

    const index = path.join(resolved, INDEX_FILE);
    const indexInfo = await statIfPresent(index);
    if (indexInfo?.isFile()) return { status: Status.OK, file: index };
    return { status: Status.FORBIDDEN };
}

async function statIfPresent(target) {
    try {
        return await stat(target);
    } catch (error) {
        if (MISSING_PATH_CODES.has(error.code)) return null;
        throw error;
    }
}

function sendFile(request, response, file) {
    response.writeHead(Status.OK, { 'Content-Type': contentTypeOf(file), 'Cache-Control': 'no-store' });
    if (request.method === 'HEAD') {
        response.end();
        return;
    }
    createReadStream(file)
        .on('error', (error) => failRequest(response, error))
        .pipe(response);
}

const contentTypeOf = (file) => MIME_TYPES[path.extname(file).toLowerCase()] ?? FALLBACK_CONTENT_TYPE;

function reply(response, status) {
    response.writeHead(status, { 'Content-Type': 'text/plain; charset=utf-8' });
    response.end(http.STATUS_CODES[status]);
}

function failRequest(response, error) {
    console.error('Static server could not answer a request:', error);
    if (response.headersSent) {
        response.destroy();
        return;
    }
    reply(response, Status.INTERNAL_SERVER_ERROR);
}
