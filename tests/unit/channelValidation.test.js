import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
    hostLabel,
    normalizeHost,
    validateChannelInput,
    validateConnectionInput,
} from '../../js/core/channelValidation.js';

test.describe('normalizeHost', () => {
    test('adds http:// when the user typed only an address and port', () => {
        assert.deepEqual(normalizeHost('192.168.1.5:9996'), { host: 'http://192.168.1.5:9996' });
        assert.deepEqual(normalizeHost('localhost:9996'), { host: 'http://localhost:9996' });
        assert.deepEqual(normalizeHost('[::1]:9996'), { host: 'http://[::1]:9996' });
    });

    test('keeps an explicit http or https scheme', () => {
        assert.deepEqual(normalizeHost('https://nvr.example.com'), { host: 'https://nvr.example.com' });
        assert.deepEqual(normalizeHost('http://cam.local:9996'), { host: 'http://cam.local:9996' });
    });

    test('trims spaces and trailing slashes', () => {
        assert.deepEqual(normalizeHost('  http://cam.local:9996///  '), { host: 'http://cam.local:9996' });
    });

    test('keeps the sub-path of a reverse proxy, without its trailing slash', () => {
        assert.deepEqual(normalizeHost('https://example.com/mediamtx/'), { host: 'https://example.com/mediamtx' });
    });

    test('drops a query string and a fragment, which would corrupt the URLs built from the host', () => {
        assert.deepEqual(normalizeHost('http://cam.local:9996/?a=1#top'), { host: 'http://cam.local:9996' });
    });

    test('asks for a host, rather than calling it invalid, when none was typed', () => {
        const forEmpty = normalizeHost('   ').error;

        assert.match(forEmpty, /host/i);
        assert.notEqual(forEmpty, normalizeHost('not a host!').error);
    });

    test('refuses schemes other than http and https', () => {
        for (const input of ['ftp://cam.local', 'file:///etc/passwd', 'javascript://cam.local%0Aalert(1)', 'ws://cam.local']) {
            assert.match(normalizeHost(input).error, /http/i, input);
        }
    });

    test('refuses text that is not an address at all', () => {
        for (const input of ['http://', 'not a host!', 'http://exa mple.com', 'javascript:alert(1)']) {
            assert.ok(normalizeHost(input).error, input);
        }
    });

    test('refuses whitespace inside the address, rather than dropping or encoding it', () => {
        // Parsers disagree on it: Node refuses a space in a host, Chromium turns it into %20,
        // and both silently drop a tab or a line break.
        for (const input of ['http://cam local:9996', 'cam.local:9996/my path', 'http://cam.local\t:9996', 'http://cam.local:\n9996']) {
            assert.match(normalizeHost(input).error, /valid address/i, JSON.stringify(input));
        }
    });

    test('refuses a user name or password in the address, which fetch() cannot send', () => {
        assert.match(normalizeHost('http://admin:secret@cam.local:9996').error, /user name|password/i);
    });
});

test.describe('hostLabel', () => {
    test('is the host name without scheme, port and path', () => {
        assert.equal(hostLabel('http://192.168.1.5:9996/mediamtx'), '192.168.1.5');
    });

    test('copes with a host saved without a scheme', () => {
        assert.equal(hostLabel('192.168.1.5:9996'), '192.168.1.5');
    });

    test('never throws: text that is no address is returned as it is', () => {
        assert.equal(hostLabel('%%%'), '%%%');
        assert.equal(hostLabel(''), '');
    });

    test('returns text with whitespace in it as it is, rather than what a parser makes of it', () => {
        assert.equal(hostLabel('not a host!'), 'not a host!');
        assert.equal(hostLabel('cam\tlocal'), 'cam\tlocal');
    });
});

test.describe('validateConnectionInput', () => {
    test('returns a normalized host and a trimmed path', () => {
        assert.deepEqual(validateConnectionInput({ host: '192.168.1.5:9996/', path: ' cam1 ' }), {
            values: { host: 'http://192.168.1.5:9996', path: 'cam1' },
        });
    });

    test('requires a path, naming the field', () => {
        assert.match(validateConnectionInput({ host: '192.168.1.5:9996', path: '  ' }).error, /path/i);
    });

    test('passes on the reason a host was refused', () => {
        assert.match(validateConnectionInput({ host: 'ftp://x', path: 'cam1' }).error, /http/i);
    });
});

test.describe('validateChannelInput', () => {
    const input = { name: ' Front door ', host: '192.168.1.5:9996', path: ' cam1 ' };

    test('returns trimmed values with a normalized host', () => {
        assert.deepEqual(validateChannelInput(input, []), {
            values: { name: 'Front door', host: 'http://192.168.1.5:9996', path: 'cam1' },
        });
    });

    test('requires a name and a path, naming the field', () => {
        assert.match(validateChannelInput({ ...input, name: '  ' }, []).error, /name/i);
        assert.match(validateChannelInput({ ...input, path: '' }, []).error, /path/i);
    });

    test('passes on the reason a host was refused', () => {
        assert.match(validateChannelInput({ ...input, host: 'ftp://x' }, []).error, /http/i);
    });

    test('refuses a name that another channel has, ignoring case and spaces around it', () => {
        const others = [{ id: '1', name: 'front DOOR' }];

        assert.match(validateChannelInput(input, others).error, /already exists/i);
    });

    test('accepts the name of a channel that the caller leaves out, as when editing that channel', () => {
        assert.ok(validateChannelInput(input, []).values);
    });
});
