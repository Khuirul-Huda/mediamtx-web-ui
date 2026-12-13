import { test } from 'node:test';
import assert from 'node:assert/strict';
import { buildListUrl, buildStreamUrl } from '../../js/core/mediamtxUrls.js';

const CHANNEL = { host: 'http://nvr.local:9996', path: 'cam1', useMp4: false };
const MORNING = { start: new Date('2026-06-15T08:00:00Z'), end: new Date('2026-06-15T09:30:15.250Z') };

test('buildListUrl asks /list for the path and the range, with the times in UTC', () => {
    assert.equal(
        buildListUrl(CHANNEL, MORNING),
        'http://nvr.local:9996/list?path=cam1&start=2026-06-15T08%3A00%3A00.000Z&end=2026-06-15T09%3A30%3A15.250Z',
    );
});

test('buildListUrl escapes a path that has reserved characters in it', () => {
    const url = buildListUrl({ ...CHANNEL, path: 'my cam/1&x=1' }, MORNING);

    assert.equal(new URL(url).searchParams.get('path'), 'my cam/1&x=1');
    assert.equal(new URL(url).searchParams.get('x'), null);
});

test('buildListUrl keeps the base path of a host that is served below a prefix', () => {
    const url = buildListUrl({ ...CHANNEL, host: 'http://nvr.local/mediamtx' }, MORNING);

    assert.equal(new URL(url).pathname, '/mediamtx/list');
});

const CLIP = { start: '2026-06-15T14:05:00.000001Z', duration: 120.5 };

test('buildStreamUrl asks /get for the clip by its start text and duration, exactly as the server listed them', () => {
    assert.equal(
        buildStreamUrl(CHANNEL, CLIP),
        'http://nvr.local:9996/get?path=cam1&start=2026-06-15T14%3A05%3A00.000001Z&duration=120.5',
    );
});

test('buildStreamUrl keeps the microseconds of the start, which the server needs to find the clip', () => {
    const url = new URL(buildStreamUrl(CHANNEL, CLIP));

    assert.equal(url.searchParams.get('start'), '2026-06-15T14:05:00.000001Z');
});

test('buildStreamUrl asks for MP4 when the channel forces it', () => {
    const url = new URL(buildStreamUrl({ ...CHANNEL, useMp4: true }, CLIP));

    assert.equal(url.searchParams.get('format'), 'mp4');
});

test('buildStreamUrl does not mention a format when the channel does not force one', () => {
    const url = new URL(buildStreamUrl(CHANNEL, CLIP));

    assert.equal(url.searchParams.has('format'), false);
});
