import { test } from 'node:test';
import assert from 'node:assert/strict';
import { countOf } from '../../js/core/plural.js';

test('counts exactly one thing in the singular', () => {
    assert.equal(countOf(1, 'Clip'), '1 Clip');
});

test('counts none in the plural, the way English does', () => {
    assert.equal(countOf(0, 'Clip'), '0 Clips');
});

test('counts two or more in the plural', () => {
    assert.equal(countOf(2, 'Clip'), '2 Clips');
    assert.equal(countOf(11, 'Clip'), '11 Clips');
    assert.equal(countOf(101, 'Clip'), '101 Clips');
});

test('keeps the word as it is given, apart from the ending', () => {
    assert.equal(countOf(1, 'recording'), '1 recording');
    assert.equal(countOf(3, 'recording'), '3 recordings');
});
