// The controls of a small screen: the menu that slides the channels in, and the recordings sheet that slides up.
// The specs stub Tailwind (see externalAssets.js), so none of these is laid out: what a spec can see is
// which classes the app puts on them, and that is what the helpers below read.
import { expect } from '@playwright/test';
import { hasClass } from './classNames.js';

const SIDEBAR_CLOSED = '-translate-x-full';
const SHEET_CLOSED = 'translate-y-full';
const SHEET_OPEN = 'translate-y-0';

export class MobileNav {
    constructor(page) {
        this.menuButton = page.locator('#menuBtn');
        this.sidebar = page.locator('#sidebar');
        this.overlay = page.locator('#mobileOverlay');
        this.recordingsButton = page.locator('#playlistToggleBtn');
        this.sheet = page.locator('#playlistPanel');
        this.sheetCloseButton = page.locator('#playlistCloseBtn');
    }

    /** The backdrop has no size without Tailwind, so the click is sent to it by hand. */
    tapOverlay() {
        return this.overlay.dispatchEvent('click');
    }

    async expectMenuOpen() {
        await expect(this.sidebar).not.toHaveClass(hasClass(SIDEBAR_CLOSED));
        await expect(this.overlay).not.toHaveClass(hasClass('hidden'));
        await expect(this.overlay).not.toHaveClass(hasClass('opacity-0'));
    }

    /** The backdrop fades for 300 ms and is then taken away, so this waits for both. */
    async expectMenuClosed() {
        await expect(this.sidebar).toHaveClass(hasClass(SIDEBAR_CLOSED));
        await expect(this.overlay).toHaveClass(hasClass('opacity-0'));
        await expect(this.overlay).toHaveClass(hasClass('hidden'));
    }

    async expectSheetOpen() {
        await expect(this.sheet).toHaveClass(hasClass(SHEET_OPEN));
        await expect(this.sheet).not.toHaveClass(hasClass(SHEET_CLOSED));
    }

    async expectSheetClosed() {
        await expect(this.sheet).toHaveClass(hasClass(SHEET_CLOSED));
        await expect(this.sheet).not.toHaveClass(hasClass(SHEET_OPEN));
    }
}
