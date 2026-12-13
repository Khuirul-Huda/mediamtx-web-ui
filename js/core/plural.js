// Counts a thing the way a sentence does: "1 Clip", "2 Clips". English only: the plural is the
// singular with an "s", which holds for every noun this app counts.

const SINGULAR_COUNT = 1;

export function countOf(count, singular) {
    const noun = count === SINGULAR_COUNT ? singular : `${singular}s`;
    return `${count} ${noun}`;
}
