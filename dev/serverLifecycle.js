// Start/stop helpers shared by the dev servers (static files and the mock MediaMTX).

/** Starts listening and resolves with the URL the server can be reached at. */
export function listen(server, { host, port }) {
    return new Promise((resolve, reject) => {
        server.once('error', reject);
        server.listen(port, host, () => {
            const boundPort = server.address().port;
            const reachableHost = host === '0.0.0.0' ? 'localhost' : host;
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
