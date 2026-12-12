import { test } from 'node:test';
import assert from 'node:assert/strict';
import { describeError } from '../../js/core/errorMessages.js';
import { ApiError, ErrorKind } from '../../js/core/apiError.js';

const http = (status, detail = '') => describeError(new ApiError(ErrorKind.HTTP, { status, detail }));

test('describeError says the server cannot be reached for a network failure, and names CORS as one cause', () => {
    const { title, hint } = describeError(new ApiError(ErrorKind.NETWORK));

    assert.equal(title, 'Cannot reach the server');
    assert.match(hint, /address/);
    assert.match(hint, /CORS/);
});

test('describeError says the server did not answer in time for a timeout', () => {
    assert.equal(describeError(new ApiError(ErrorKind.TIMEOUT)).title, 'The server did not answer in time');
});

test('describeError says the answer was not from a MediaMTX playback server for an invalid response', () => {
    const { title, hint } = describeError(new ApiError(ErrorKind.INVALID_RESPONSE));

    assert.equal(title, 'That does not look like a MediaMTX playback server');
    assert.match(hint, /not a list of recordings/);
});

test('describeError shows the status and the server\'s own reason for a rejected request', () => {
    assert.deepEqual(http(400, "path 'cam9' is not configured"), {
        title: 'The server rejected the request (400)',
        hint: "path 'cam9' is not configured",
    });
});

test('describeError still gives a hint for a rejected request when the server gave no reason', () => {
    assert.equal(http(400).title, 'The server rejected the request (400)');
    assert.match(http(400).hint, /path/);
});

test('describeError says the server asked for credentials, which this page cannot send, for a 401', () => {
    const { title, hint } = http(401);

    assert.equal(title, 'The server asked for credentials (401)');
    assert.match(hint, /cannot send/);
});

test('describeError says access was refused for a 403', () => {
    assert.equal(http(403).title, 'The server refused access (403)');
});

test('describeError says the server failed for a 5xx, with its reason when it gave one', () => {
    assert.equal(http(500).title, 'The server failed (500)');
    assert.equal(http(503, 'try later').hint, 'try later');
});

test('describeError reports any other failing status with the status in the title', () => {
    assert.equal(http(302).title, 'The server answered unexpectedly (302)');
});

test('describeError says something went wrong, without leaking details, for an error that is not an ApiError', () => {
    const { title, hint } = describeError(new RangeError('Invalid time value'));

    assert.equal(title, 'Something went wrong');
    assert.equal(hint, 'See the browser console for details.');
});

test('describeError tells the classes of HTTP status apart exactly at their edges', () => {
    const titleOf = (status) => http(status).title.replace(/ \(\d+\)$/, '');

    assert.equal(titleOf(399), 'The server answered unexpectedly');
    assert.equal(titleOf(400), 'The server rejected the request');
    assert.equal(titleOf(499), 'The server rejected the request');
    assert.equal(titleOf(500), 'The server failed');
    assert.equal(titleOf(599), 'The server failed');
    assert.equal(titleOf(600), 'The server answered unexpectedly');
});
