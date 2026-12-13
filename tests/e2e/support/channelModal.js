// The add/edit channel dialog.
export class ChannelModal {
    constructor(page) {
        this.root = page.locator('#channelModal');
        this.title = page.locator('#modalTitle');
        this.name = page.locator('#modalChannelName');
        this.host = page.locator('#modalHost');
        this.path = page.locator('#modalPath');
        this.forceMp4 = page.locator('#modalFormatToggle');
        this.closeButton = page.locator('#closeModalBtn');
        this.subtitle = page.locator('#modalSubtitle');
        this.connectionStatus = page.locator('#connectionStatus');
        this.saveButton = this.root.getByRole('button', { name: /(Save|Update) Channel/ });
        this.testConnectionButton = this.root.getByRole('button', { name: 'Test Connection' });
        this.cancelButton = this.root.getByRole('button', { name: 'Cancel' });
    }

    async fill({ name, host, path, forceMp4 = false }) {
        await this.name.fill(name);
        await this.host.fill(host);
        await this.path.fill(path);
        await this.forceMp4.setChecked(forceMp4);
    }
}
