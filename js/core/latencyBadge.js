// How the latency reading of a channel looks in its badge. Pure: the reading comes in, the look goes out.

// What is recorded for a channel whose server did not answer. Any negative reading means the same.
export const LATENCY_UNREACHABLE = -1;

const GOOD_BELOW_MS = 100;
const MEDIUM_BELOW_MS = 300;

const isNotMeasuredYet = (latency) => latency === null;
const isUnreachable = (latency) => latency < 0;

function classOfAnswerTaking(milliseconds) {
    if (milliseconds < GOOD_BELOW_MS) return 'latency-good';
    if (milliseconds < MEDIUM_BELOW_MS) return 'latency-medium';
    return 'latency-bad';
}

// `latency` is a number of milliseconds, or null while the channel has not been measured
export function describeLatency(latency) {
    if (isNotMeasuredYet(latency)) return { className: 'latency-unknown', text: '...' };
    if (isUnreachable(latency)) return { className: 'latency-unknown', text: 'N/A' };

    return { className: classOfAnswerTaking(latency), text: `${latency}ms` };
}
