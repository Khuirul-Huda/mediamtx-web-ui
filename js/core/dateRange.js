// The range of dates the user typed into the two date-time fields.

const MESSAGES = Object.freeze({
    startMissing: 'Pick a start date and time.',
    endMissing: 'Pick an end date and time.',
});

/**
 * Reads the text of the two fields ("YYYY-MM-DDTHH:mm", local time).
 * @returns {{ values: { start: Date, end: Date } } | { error: string }}
 */
export function parseRange({ start, end }) {
    const from = parseDateTime(start);
    if (from === null) return { error: MESSAGES.startMissing };

    const to = parseDateTime(end);
    if (to === null) return { error: MESSAGES.endMissing };

    return { values: { start: from, end: to } };
}

/** The Date the text names, or null for text that is empty or not a date (an emptied field has the value ""). */
function parseDateTime(text) {
    if (typeof text !== 'string' || text.trim() === '') return null;

    const date = new Date(text);
    return Number.isNaN(date.getTime()) ? null : date;
}
