// Stand-in for pages that are not built yet (watch, paths, clients, storage).
import { h } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { ROUTES } from '../router.js';

const COMING_SOON = 'This page is coming soon.';

/** Renders the coming-soon page for the current route. */
export function render(container, context) {
  const label = ROUTES[context.route.name].label;
  container.replaceChildren(
    pageHeader({ title: label }),
    h('section', { class: 'section' }, h('p', { class: 'sub' }, COMING_SOON)),
  );
  return () => {};
}
