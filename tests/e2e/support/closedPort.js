import net from 'node:net';

const LOOPBACK = '127.0.0.1';
const ANY_FREE_PORT = 0;

/** A localhost port that nothing listens on, so connecting to it is refused straight away. */
export function closedPort() {
    return new Promise((resolve, reject) => {
        const probe = net.createServer();
        probe.once('error', reject);
        probe.listen(ANY_FREE_PORT, LOOPBACK, () => {
            const { port } = probe.address();
            probe.close(() => resolve(port));
        });
    });
}
