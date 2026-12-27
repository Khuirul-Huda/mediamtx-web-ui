// Keeps a list of elements in step with a list of items without rebuilding the ones that stay,
// so a playing video is not restarted every time the paths list is refreshed.

/**
 * Creates the updater for container. keyOf(item) names an item; create(item) returns
 * {element, update(item), destroy()}. The result's update(items) applies a new list and
 * destroy() removes everything.
 */
export function createKeyedList({ container, keyOf, create }) {
  const entries = new Map();

  function remove(key) {
    const entry = entries.get(key);
    entry.destroy?.();
    entry.element.remove();
    entries.delete(key);
  }

  function upsert(item) {
    const key = keyOf(item);
    let entry = entries.get(key);
    if (!entry) {
      entry = create(item);
      entries.set(key, entry);
    }
    entry.update(item);
    return entry;
  }

  /** Moves an element only when it is out of place: moving a video can interrupt it. */
  function place(element, index) {
    if (container.children[index] !== element) {
      container.insertBefore(element, container.children[index] ?? null);
    }
  }

  return {
    update(items) {
      const wanted = new Set(items.map(keyOf));
      [...entries.keys()].filter((key) => !wanted.has(key)).forEach(remove);
      items.forEach((item, index) => place(upsert(item).element, index));
    },
    destroy() {
      [...entries.keys()].forEach(remove);
    },
  };
}
