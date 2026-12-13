// Per-path totals for the storage page, computed from the segments the server lists.
/** Count, oldest and newest start (epoch ms or null when empty) and total seconds for each path. */
export function summarizeRecordings(items) {
  return items.map(({ name, segments }) => {
    const starts = segments.map((segment) => Date.parse(segment.start));
    return {
      name,
      count: segments.length,
      oldestMs: starts.length ? Math.min(...starts) : null,
      newestMs: starts.length ? Math.max(...starts) : null,
      totalSeconds: segments.reduce((sum, segment) => sum + segment.duration, 0),
    };
  });
}
