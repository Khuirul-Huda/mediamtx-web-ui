// The channel list in the sidebar, and the dialog that adds or edits its entries.
import { ChannelModal } from './channelModal.js';

export class ChannelsPanel {
    constructor(page) {
        this.list = page.locator('#channelsContainer');
        this.rows = page.getByTestId('channel');
        this.addButton = page.getByRole('button', { name: 'Add New Channel' });
        this.modal = new ChannelModal(page);
    }

    row(name) {
        return this.rows.filter({ hasText: name });
    }

    async add(channel) {
        await this.addButton.click();
        await this.modal.fill(channel);
        await this.modal.saveButton.click();
    }

    select(name) {
        return this.row(name).getByText(name, { exact: true }).click();
    }

    edit(name) {
        return this.row(name).getByTitle('Edit channel').click();
    }

    remove(name) {
        return this.row(name).getByTitle('Delete channel').click();
    }
}
