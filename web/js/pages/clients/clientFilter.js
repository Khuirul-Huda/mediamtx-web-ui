// Filters for the clients list: the protocol chips and the search box. Pure functions.
const ALL_KINDS = 'all';

/** The protocol kinds present in the clients, each once, in the order they first appear. */
export function kindsOf(clients) {
  return [...new Set(clients.map((client) => client.kind))];
}

/** Clients of one kind (or every kind for 'all') whose address or path contains the query. */
export function filterClients(clients, { kind, query }) {
  const needle = query.toLowerCase();
  return clients.filter((client) => (kind === ALL_KINDS || client.kind === kind)
    && `${client.remoteAddr} ${client.path}`.toLowerCase().includes(needle));
}

export { ALL_KINDS };
