// Lets a spec decide when, and how, the answer to one recordings query reaches the page, so it can make
// an old answer arrive after a newer one.

const FRAMES_FOR_THE_PAGE_TO_REACT = 2;

/**
 * Holds back the next recordings query for `path` (latency probes are not queries, and later queries
 * go through untouched) until the spec delivers an answer or cuts it off.
 *
 * `held` resolves once the query has been caught: await it before doing anything that is meant to
 * come after the query. Delivering after the app has abandoned the request is allowed: the browser
 * then has no request left to answer, which is exactly what a correct app shows. Whatever a late
 * answer could change on the page has been changed by the time deliver() returns, because it also
 * waits for the page to draw.
 */
export async function holdNextQuery(page, path) {
    let route = null;
    let markHeld;
    const held = new Promise((resolve) => {
        markHeld = resolve;
    });
    await page.route(isRecordingsQuery(path), (incoming) => {
        if (route) return incoming.fallback();
        route = incoming;
        markHeld();
    });

    const release = async (action) => {
        await held;
        await action(route).catch(() => {});
        await waitForPageToReact(page);
    };

    return {
        held,
        /** The server answers, late, with these clips. */
        deliver: (clips) => release((caught) => caught.fulfill({
            status: 200,
            contentType: 'application/json',
            headers: { 'Access-Control-Allow-Origin': '*' },
            body: JSON.stringify(clips),
        })),
        /** The connection breaks, late. */
        cutOff: () => release((caught) => caught.abort('connectionreset')),
    };
}

/** Gives the page the time to run what an event started: two frames have been drawn. */
export function waitForPageToReact(page) {
    return page.evaluate(
        (frames) => new Promise((resolve) => {
            const waitForFrame = (remaining) => (remaining === 0 ? resolve() : requestAnimationFrame(() => waitForFrame(remaining - 1)));
            waitForFrame(frames);
        }),
        FRAMES_FOR_THE_PAGE_TO_REACT,
    );
}

function isRecordingsQuery(path) {
    return (url) => url.pathname === '/list' && url.searchParams.get('path') === path && !isLatencyProbe(url);
}

/** The UI measures latency with an empty range: start and end are the same instant. */
const isLatencyProbe = (url) => url.searchParams.get('start') === url.searchParams.get('end');
