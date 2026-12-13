// The addresses of the MediaMTX playback server, built in one place.

/** The recordings of a channel between two instants (Dates), listed by `GET /list`. */
export function buildListUrl({ host, path }, { start, end }) {
    return `${host}/list?path=${encodeURIComponent(path)}&start=${encodeURIComponent(start.toISOString())}&end=${encodeURIComponent(end.toISOString())}`;
}

/**
 * One clip as `GET /get` serves it. `start` stays the text the server listed: MediaMTX answers 404
 * for a start even a few microseconds off, so it must not go through a Date, which keeps milliseconds only.
 */
export function buildStreamUrl({ host, path, useMp4 }, { start, duration }) {
    const url = `${host}/get?path=${encodeURIComponent(path)}&start=${encodeURIComponent(start)}&duration=${duration}`;
    return useMp4 ? `${url}&format=mp4` : url;
}
