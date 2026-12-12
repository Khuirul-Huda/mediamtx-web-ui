// Runs one job at a time and makes sure only the newest one counts, however late an older one finishes.

const STALE = Object.freeze({ stale: true });

export class LatestOnly {
    #running = null;

    /**
     * Starts `task(signal)` as the newest run and aborts the signal of the one it replaces.
     * @returns {Promise<{ stale: true } | { stale: false, value: any }>} stale when a newer run, or cancel(),
     *   came first, whether this run then succeeded or failed. A newest run that fails rejects with its error.
     */
    async run(task) {
        this.cancel();
        const controller = new AbortController();
        this.#running = controller;

        try {
            const value = await task(controller.signal);
            return controller.signal.aborted ? STALE : { stale: false, value };
        } catch (error) {
            if (controller.signal.aborted) return STALE;
            throw error;
        } finally {
            if (this.#running === controller) this.#running = null;
        }
    }

    /** Makes the run in flight stale, as if a newer one had replaced it. */
    cancel() {
        this.#running?.abort();
        this.#running = null;
    }
}
