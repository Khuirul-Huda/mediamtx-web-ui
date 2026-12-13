// `npm run mock`: serves demo recordings for cam1 and cam2, so the UI can be explored without a camera.
import { createMockMediamtx } from './mockMediamtx.js';
import { ALL_INTERFACES } from './serverLifecycle.js';

const MEDIAMTX_PLAYBACK_PORT = 9996;
const DEMO_PATHS = ['cam1', 'cam2'];
const DAYS_OF_HISTORY = 3;
const DEMO_CLIPS = [
    { startHour: 8, minutes: 45 },
    { startHour: 12, minutes: 10 },
    { startHour: 19, minutes: 30 },
];
const SECONDS_PER_MINUTE = 60;

function clipOn(daysAgo, { startHour, minutes }) {
    const start = new Date();
    start.setDate(start.getDate() - daysAgo);
    start.setHours(startHour, 0, 0, 0);
    return { start: start.toISOString(), duration: minutes * SECONDS_PER_MINUTE };
}

function demoRecordings() {
    const days = Array.from({ length: DAYS_OF_HISTORY }, (_, daysAgo) => daysAgo);
    return days.flatMap((daysAgo) => DEMO_CLIPS.map((clip) => clipOn(daysAgo, clip)));
}

const port = Number(process.env.PORT || MEDIAMTX_PLAYBACK_PORT);
const mock = createMockMediamtx({ host: ALL_INTERFACES, port });
for (const name of DEMO_PATHS) mock.setRecordings(name, demoRecordings());

const { url } = await mock.start();
console.log(`Mock MediaMTX playback API at ${url}`);
console.log(`In the UI, add a channel with host ${url} and stream path ${DEMO_PATHS.join(' or ')}.`);
