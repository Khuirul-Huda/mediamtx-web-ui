// The look of what privacy mode hides. Pure: the mode comes in, the class goes out.

export const PRIVACY_BLUR_CLASS = 'privacy-blur';

export function blurClassFor(privacyMode) {
    return privacyMode ? PRIVACY_BLUR_CLASS : '';
}
