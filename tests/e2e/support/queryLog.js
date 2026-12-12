// Records the recordings queries the page makes (latency probes are not queries), including ones it
// abandons before they are answered. Call it before the page is opened.

export function logRecordingsQueries(page) {
    const queries = [];
    page.on('request', (request) => {
        const { pathname, searchParams } = new URL(request.url());
        const isQuery = pathname === '/list' && searchParams.get('start') !== searchParams.get('end');
        if (isQuery) queries.push({ path: searchParams.get('path'), start: searchParams.get('start'), end: searchParams.get('end') });
    });
    return queries;
}
