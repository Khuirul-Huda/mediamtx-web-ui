// The recordings list, the clip counter and the details of the clip being played.
export class RecordingsPanel {
    constructor(page) {
        this.list = page.locator('#playlistContainer');
        this.clips = page.getByTestId('recording');
        this.clipCount = page.locator('#itemCountBadge');
        this.lastUpdated = page.locator('#lastUpdated');
        this.title = page.locator('#videoTitle');
        this.duration = page.locator('#videoDuration');
        this.streamUrl = page.locator('#videoUrlDisplay');
        this.refreshButton = page.getByTitle('Refresh');
    }
}
