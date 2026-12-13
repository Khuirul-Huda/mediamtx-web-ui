// The extra MediaMTX settings of a channel as rows of key and text, and back. A value is read as JSON
// when it parses (5, true, ["a"]), and as plain text otherwise.

/** The value of a row's text: JSON when it parses, otherwise the text itself. */
export function parseExtraValue(text) {
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}

/** The text that shows a stored value. A string that would parse as another type is quoted, so it round-trips. */
export function valueText(value) {
  if (typeof value !== 'string') {
    return JSON.stringify(value);
  }
  return isJsonLiteral(value) ? JSON.stringify(value) : value;
}

function isJsonLiteral(text) {
  try {
    JSON.parse(text);
    return true;
  } catch {
    return false;
  }
}

/** The editable rows for a saved extras object. */
export function rowsFromExtras(extras) {
  return Object.entries(extras ?? {}).map(([key, value]) => ({ key, text: valueText(value) }));
}

/** The extras object for the rows. A row with a blank key is left out. */
export function extrasFromRows(rows) {
  const extras = {};
  for (const { key, text } of rows) {
    const name = key.trim();
    if (name !== '') {
      extras[name] = parseExtraValue(text);
    }
  }
  return extras;
}

/** True when two extras objects hold the same keys with the same values. */
export function sameExtras(a, b) {
  return JSON.stringify(sortedEntries(a)) === JSON.stringify(sortedEntries(b));
}

function sortedEntries(extras) {
  return Object.entries(extras).sort(([x], [y]) => (x < y ? -1 : x > y ? 1 : 0));
}
