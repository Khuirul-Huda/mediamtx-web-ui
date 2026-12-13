// The app loads Tailwind, Font Awesome and Google Fonts from CDNs. Tests must not depend on the
// internet, so each CDN is replaced by a stub and any other request that would leave the machine is refused.

const LOOPBACK_HOSTS = new Set(['127.0.0.1', 'localhost', '[::1]']);

// The real Tailwind Play CDN generates utility classes at runtime. The tests only need what the app's
// behaviour depends on: `tailwind.config = ...` must not throw, and `.hidden` must hide elements
// (the channel modal is shown and hidden with it). Visual layout is out of scope for these tests.
const TAILWIND_STUB = `
window.tailwind = {};
const hiddenRule = document.createElement('style');
hiddenRule.textContent = '.hidden { display: none !important; }';
document.head.appendChild(hiddenRule);
`;

const STUBS = [
    { pattern: 'https://cdn.tailwindcss.com/**', contentType: 'text/javascript', body: TAILWIND_STUB },
    { pattern: 'https://cdnjs.cloudflare.com/**', contentType: 'text/css', body: '' },
    { pattern: 'https://fonts.googleapis.com/**', contentType: 'text/css', body: '' },
];

const leavesTheMachine = (url) => !LOOPBACK_HOSTS.has(url.hostname);

/**
 * Stubs the CDN assets and refuses every other non-local request.
 * Returns the list of refused URLs, which fills up while the test runs.
 */
export async function stubExternalAssets(context) {
    const refused = [];
    // Playwright tries routes in reverse order of registration, so the catch-all goes first.
    await context.route(leavesTheMachine, (route) => {
        refused.push(route.request().url());
        return route.abort('blockedbyclient');
    });
    for (const { pattern, contentType, body } of STUBS) {
        await context.route(pattern, (route) => route.fulfill({ contentType, body }));
    }
    return refused;
}
