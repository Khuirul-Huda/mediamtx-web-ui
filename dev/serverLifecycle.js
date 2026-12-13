// Start/stop helpers shared by the dev servers (static files and the mock MediaMTX).

export const ALL_INTERFACES = '0.0.0.0';
const LOCALHOST = 'localhost';

/** Starts listening and resolves with the URL the server can be reached at. */
export function listen(server, { host, port }) {
    return new Promise((resolve, reject) => {
        server.once('error', reject);
        server.listen(port, host, () => {
            server.off('error', reject);
            const { port: boundPort } = server.address();
            const reachableHost = host === ALL_INTERFACES ? LOCALHOST : host;
            resolve({ url: `http://${reachableHost}:${boundPort}`, port: boundPort });
        });
    });
}

/** Stops the server, dropping keep-alive and never-answered connections so it cannot hang. */
export function shutdown(server) {
    return new Promise((resolve) => {
        server.close(() => resolve());
        server.closeAllConnections();
    });
}
