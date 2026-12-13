// Picks free loopback TCP ports for the processes of one run.
import net from 'node:net';

const LOOPBACK = '127.0.0.1';

function listenOnFreePort() {
  return new Promise((resolve, reject) => {
    const server = net.createServer();
    server.once('error', reject);
    server.listen(0, LOOPBACK, () => resolve(server));
  });
}

function closeServer(server) {
  return new Promise((resolve) => server.close(() => resolve()));
}

/** Returns count distinct free loopback ports. The probes stay open until all are chosen, so no port repeats. */
export async function freeLoopbackPorts(count) {
  const servers = await Promise.all(Array.from({ length: count }, listenOnFreePort));
  const ports = servers.map((server) => server.address().port);
  await Promise.all(servers.map(closeServer));
  return ports;
}
