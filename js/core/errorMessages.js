// What to tell the user about a failed request: a short title and a hint about what to do.
import { ApiError, ErrorKind } from './apiError.js';

const HTTP_UNAUTHORIZED = 401;
const HTTP_FORBIDDEN = 403;
const HTTP_CLIENT_ERRORS = { from: 400, to: 499 };
const HTTP_SERVER_ERRORS = { from: 500, to: 599 };

const NETWORK = {
    title: 'Cannot reach the server',
    hint: 'Check the address and that the server is running. If it is, its CORS settings may be blocking this page.',
};
const TIMEOUT = {
    title: 'The server did not answer in time',
    hint: 'It may be switched off, or unreachable from this device.',
};
const INVALID_RESPONSE = {
    title: 'That does not look like a MediaMTX playback server',
    hint: 'Its answer was not a list of recordings. Check the host and port.',
};
const UNEXPECTED = {
    title: 'Something went wrong',
    hint: 'See the browser console for details.',
};

/** @returns {{ title: string, hint: string }} */
export function describeError(error) {
    if (!(error instanceof ApiError)) return UNEXPECTED;

    switch (error.kind) {
        case ErrorKind.NETWORK:
            return NETWORK;
        case ErrorKind.TIMEOUT:
            return TIMEOUT;
        case ErrorKind.INVALID_RESPONSE:
            return INVALID_RESPONSE;
        default:
            return describeHttpError(error);
    }
}

function describeHttpError({ status, detail }) {
    if (status === HTTP_UNAUTHORIZED) {
        return { title: `The server asked for credentials (${status})`, hint: detail || 'This page cannot send them.' };
    }
    if (status === HTTP_FORBIDDEN) {
        return { title: `The server refused access (${status})`, hint: detail || "Check the server's permissions for this address." };
    }
    if (isWithin(status, HTTP_SERVER_ERRORS)) {
        return { title: `The server failed (${status})`, hint: detail || 'Try again in a moment.' };
    }
    if (isWithin(status, HTTP_CLIENT_ERRORS)) {
        return { title: `The server rejected the request (${status})`, hint: detail || "Check the channel's path and the dates." };
    }
    return { title: `The server answered unexpectedly (${status})`, hint: detail };
}

const isWithin = (status, { from, to }) => status >= from && status <= to;
