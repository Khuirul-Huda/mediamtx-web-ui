// Hides the kiosk's controls after a few idle seconds. A tap while they are hidden only brings
// them back; it does not also open the tile under the finger.

const IDLE_MS = 4000;
const IDLE_CLASS = 'idle';
const WAKE_EVENTS = ['pointermove', 'keydown', 'focusin'];

/** Watches root for activity. Returns the function that stops watching. */
export function autoHide(root) {
  let timer = null;
  let wokeByTap = false;

  // An open drop-down list sends no events here; hiding its select would close it.
  function hide() {
    if (root.querySelector('select:focus')) {
      wake();
      return;
    }
    root.classList.add(IDLE_CLASS);
  }

  function wake() {
    clearTimeout(timer);
    root.classList.remove(IDLE_CLASS);
    timer = setTimeout(hide, IDLE_MS);
  }

  function onPointerDown() {
    wokeByTap = root.classList.contains(IDLE_CLASS);
    wake();
  }

  function onClick(event) {
    if (wokeByTap) {
      wokeByTap = false;
      event.preventDefault();
      event.stopPropagation();
    }
  }

  WAKE_EVENTS.forEach((name) => root.addEventListener(name, wake));
  root.addEventListener('pointerdown', onPointerDown, true);
  root.addEventListener('click', onClick, true);
  wake();
  return () => clearTimeout(timer);
}
