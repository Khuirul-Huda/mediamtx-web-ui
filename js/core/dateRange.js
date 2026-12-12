// The range of dates the user typed into the two date-time fields.

const MS_PER_MINUTE = 60_000;
const LAST_SECOND = 59;
const LAST_MILLISECOND = 999;
const INPUT_VALUE_LENGTH = 'YYYY-MM-DDTHH:mm'.length;

const MESSAGES = Object.freeze({
    startMissing: 'Pick a start date and time.',
    endMissing: 'Pick an end date and time.',
});

/**
 * Reads the text of the two fields ("YYYY-MM-DDTHH:mm", local time). A field can only say a minute,
 * so the range runs from the start of the first minute to the end of the last: "ends at 09:30"
 * includes a clip that starts at 09:30:20.
 * @returns {{ values: { start: Date, end: Date } } | { error: string }}
 */
export function parseRange({ start, end }) {
    const from = parseDateTime(start);
    if (from === null) return { error: MESSAGES.startMissing };

    const to = parseDateTime(end);
    if (to === null) return { error: MESSAGES.endMissing };

    return { values: { start: from, end: endOfMinute(to) } };
}

/** The first and last instants of the local day `date` is in. */
export function dayBounds(date) {
    const start = new Date(date);
    start.setHours(0, 0, 0, 0);
    const end = new Date(date);
    end.setHours(23, 59, LAST_SECOND, LAST_MILLISECOND);
    return { start, end };
}

/** `date` as a date-time field holds it: local time down to the minute, "YYYY-MM-DDTHH:mm". */
export function toInputValue(date) {
    const localAsUtc = new Date(date.getTime() - date.getTimezoneOffset() * MS_PER_MINUTE);
    return localAsUtc.toISOString().slice(0, INPUT_VALUE_LENGTH);
}

function endOfMinute(date) {
    const end = new Date(date);
    end.setSeconds(LAST_SECOND, LAST_MILLISECOND);
    return end;
}

/** The Date the text names, or null for text that is empty or not a date (an emptied field has the value ""). */
function parseDateTime(text) {
    if (typeof text !== 'string' || text.trim() === '') return null;

    const date = new Date(text);
    return Number.isNaN(date.getTime()) ? null : date;
}
