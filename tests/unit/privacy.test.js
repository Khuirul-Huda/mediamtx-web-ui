import { test } from 'node:test';
import assert from 'node:assert/strict';
import { blurClassFor, PRIVACY_BLUR_CLASS } from '../../js/core/privacy.js';

test('blurs what privacy mode hides while it is on', () => {
    assert.equal(blurClassFor(true), PRIVACY_BLUR_CLASS);
});

test('adds no class while privacy mode is off, so nothing is blurred', () => {
    assert.equal(blurClassFor(false), '');
});

test('names the class the stylesheet blurs', () => {
    assert.equal(PRIVACY_BLUR_CLASS, 'privacy-blur');
});
