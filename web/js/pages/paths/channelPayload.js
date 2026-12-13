// The values of the channel sheet and the request bodies they become. A channel's source
// comes back with its password masked, so it is sent only when the operator changed it.
const EDITABLE_FIELDS = Object.freeze(['name', 'path', 'source', 'description', 'record']);

/** The sheet values for a channel (or for a new channel when channel is null). */
export function channelValues(channel) {
  return {
    name: channel?.name ?? '',
    path: channel?.path ?? '',
    source: channel?.source ?? '',
    description: channel?.description ?? '',
    record: channel?.record ?? false,
  };
}

/** The fields whose values differ from the saved ones: the body of a PATCH. */
export function changedFields(initial, values) {
  const changed = {};
  for (const key of EDITABLE_FIELDS) {
    if (values[key] !== initial[key]) {
      changed[key] = values[key];
    }
  }
  return changed;
}

/** The body of a POST for a new channel. An empty source is left out. */
export function createBody(values) {
  const { source, ...rest } = values;
  return source ? { ...rest, source } : rest;
}
