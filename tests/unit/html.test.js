import { test } from 'node:test';
import assert from 'node:assert/strict';
import { escapeHtml, html } from '../../js/core/html.js';

test('escapeHtml neutralizes every character that can open a tag or end an attribute', () => {
    assert.equal(escapeHtml(`<a href="x" title='y'>&</a>`), '&lt;a href=&quot;x&quot; title=&#39;y&#39;&gt;&amp;&lt;/a&gt;');
});

test('html escapes interpolated text, so a name cannot become markup', () => {
    const name = '<img src=x onerror=alert(1)>';

    assert.equal(String(html`<b>${name}</b>`), '<b>&lt;img src=x onerror=alert(1)&gt;</b>');
});

test('html escapes quotes, so a value cannot break out of an attribute', () => {
    const title = '" onmouseover="alert(1)';

    assert.equal(String(html`<a title="${title}">`), '<a title="&quot; onmouseover=&quot;alert(1)">');
});

test('html leaves the markup written in the template itself alone', () => {
    assert.equal(String(html`<p class="a">${'x'}</p>`), '<p class="a">x</p>');
});

test('html does not escape a nested html template a second time', () => {
    const inner = html`<i>${'<tag>'}</i>`;

    assert.equal(String(html`<p>${inner}</p>`), '<p><i>&lt;tag&gt;</i></p>');
});

test('html prints numbers and renders nothing for null, undefined and false', () => {
    assert.equal(String(html`${42}|${null}|${undefined}|${false}|`), '42||||');
});

test('html assigned to innerHTML-style sinks arrives as a string', () => {
    assert.equal(`${html`<b>${'&'}</b>`}`, '<b>&amp;</b>');
});
