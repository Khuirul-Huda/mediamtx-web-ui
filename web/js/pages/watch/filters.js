// The tabs that narrow the home screen: all cameras, live, recording or offline.

export const FILTERS = Object.freeze([
  { id: 'all', label: 'All', matches: () => true },
  { id: 'live', label: 'Live', matches: (path) => path.online === true },
  { id: 'recording', label: 'Recording', matches: (path) => path.recording === true },
  { id: 'offline', label: 'Offline', matches: (path) => path.online !== true },
]);

export const ALL_FILTER = FILTERS[0];

/** The paths a filter lets through. */
export function filterPaths(paths, filter) {
  return paths.filter(filter.matches);
}

/** The camera the big picture shows: the chosen one, else the first that is live, else the first. */
export function featuredPath(paths, chosenName) {
  return paths.find((path) => path.name === chosenName)
    ?? paths.find((path) => path.online === true)
    ?? paths[0]
    ?? null;
}

/** The name one step before or after current, going round at the ends. */
export function neighbourName(paths, currentName, step) {
  if (paths.length === 0) {
    return '';
  }
  const at = paths.findIndex((path) => path.name === currentName);
  return paths[(at + step + paths.length) % paths.length].name;
}
