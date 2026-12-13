// The recordings list, the clip counter and the details of the clip being played.
export class RecordingsPanel {
    constructor(page) {
        this.page = page;
        this.list = page.locator('#playlistContainer');
        this.clips = page.getByTestId('recording');
        this.clipCount = page.locator('#itemCountBadge');
        this.lastUpdated = page.locator('#lastUpdated');
        this.title = page.locator('#videoTitle');
        this.duration = page.locator('#videoDuration');
        this.streamUrl = page.locator('#videoUrlDisplay');
        this.refreshButton = page.getByTitle('Refresh');
        this.player = page.locator('#mainPlayer');
        this.playerPlaceholder = page.locator('#playerPlaceholder');
        this.downloadButton = page.locator('#downloadBtn');
        this.downloadLabel = page.locator('#downloadText');
        this.copyUrlButton = page.locator('#copyUrlBtn');
    }

    /** The clip that starts at exactly this timestamp, wherever it is in the list. */
    clipStartingAt(start) {
        return this.page.locator(`[data-testid="recording"][data-start="${start}"]`);
    }
}
