// Serves this folder for local use: `npm start` (or `bun run server.js`).
// PORT (default 8123) and HOST (default 0.0.0.0, so a phone on the LAN can open it) are configurable.
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createStaticServer } from './dev/staticServer.js';

const root = path.dirname(fileURLToPath(import.meta.url));
const host = process.env.HOST || '0.0.0.0';
const port = Number(process.env.PORT || 8123);

try {
    const { url } = await createStaticServer({ root, host, port }).start();
    console.log(`Serving ${root} at ${url}`);
} catch (error) {
    console.error(error.code === 'EADDRINUSE' ? `Port ${port} is already in use. Pick another with PORT=<number>.` : error);
    process.exit(1);
}
