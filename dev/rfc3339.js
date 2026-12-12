// RFC 3339 timestamps at the microsecond precision MediaMTX reports for recording starts.
// Date stops at milliseconds, so timestamps become a BigInt count of microseconds since the epoch.

const TIMESTAMP = /^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})$/;
const MICROS_PER_MILLISECOND = 1000n;
const MICRO_DIGITS = 6;

/** Microseconds since the epoch, or null when the text is not an RFC 3339 timestamp. */
export function toMicros(text) {
    const match = TIMESTAMP.exec(text ?? '');
    if (!match) return null;

    const [, wholeSeconds, fraction = '', offset] = match;
    const millis = Date.parse(`${wholeSeconds}${offset}`);
    if (Number.isNaN(millis)) return null;

    const micros = fraction.padEnd(MICRO_DIGITS, '0').slice(0, MICRO_DIGITS);
    return BigInt(millis) * MICROS_PER_MILLISECOND + BigInt(micros);
}
