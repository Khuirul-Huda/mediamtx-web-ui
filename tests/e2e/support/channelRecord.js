// A channel as the app saves it in localStorage, for specs that start with channels already set up.
export function channelRecord({ id, name = id, host, path = 'cam1', useMp4 = false }) {
    return { id, name, host, path, useMp4 };
}
