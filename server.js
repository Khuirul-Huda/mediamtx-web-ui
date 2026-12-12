// Serves this folder for local use: `npm start` (or `bun run server.js`).
// PORT (default 8123) and HOST (default: all interfaces, so a phone on the LAN can open the app) are configurable.
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createStaticServer } from './dev/staticServer.js';
import { ALL_INTERFACES } from './dev/serverLifecycle.js';

const DEFAULT_PORT = 8123;
const ADDRESS_IN_USE = 'EADDRINUSE';

const root = path.dirname(fileURLToPath(import.meta.url));
const host = process.env.HOST || ALL_INTERFACES;
const port = Number(process.env.PORT || DEFAULT_PORT);

try {
    const { url } = await createStaticServer({ root, host, port }).start();
    console.log(`Serving ${root} at ${url}`);
} catch (error) {
    if (error.code !== ADDRESS_IN_USE) throw error;
    console.error(`Port ${port} is already in use. Pick another with PORT=<number>.`);
    process.exit(1);
}
