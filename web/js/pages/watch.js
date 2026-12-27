// Watch page: the home screen of cameras, or the studio for the camera named in the address.
import { renderHome } from './watch/home.js';
import { renderStudio } from './watch/studio.js';
import { selectionFrom } from './watch/selection.js';

/** Renders the watch page into container. Returns the cleanup that stops playback and the event stream. */
export function render(container, context) {
  const selection = selectionFrom(context.params);
  return selection.path ? renderStudio(container, context, selection) : renderHome(container, context);
}
