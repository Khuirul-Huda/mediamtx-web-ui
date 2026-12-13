// Markup templates that escape what they interpolate, so user-supplied text can never become markup.

const ESCAPES = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
const NEEDS_ESCAPING = /[&<>"']/g;

/** Markup that is already safe: the result of html``. It is never escaped again. */
class Markup {
    constructor(text) {
        this.text = text;
    }

    toString() {
        return this.text;
    }
}

export const escapeHtml = (value) => String(value).replace(NEEDS_ESCAPING, (character) => ESCAPES[character]);

/** A tagged template: interpolated values are escaped, except nested html`` results. */
export function html(literals, ...values) {
    const parts = literals.map((literal, index) => literal + (index < values.length ? render(values[index]) : ''));
    return new Markup(parts.join(''));
}

function render(value) {
    if (value instanceof Markup) return value.text;
    if (value === null || value === undefined || value === false) return '';
    return escapeHtml(value);
}
