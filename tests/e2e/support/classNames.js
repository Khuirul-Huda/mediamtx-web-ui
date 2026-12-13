// A whole class name, for `toHaveClass`. `\b` is no use for this: it also matches inside
// `fa-eye-slash` (when looking for `fa-eye`) and `hover:text-brand-400` (when looking for `text-brand-400`).
export const hasClass = (name) => new RegExp(`(^|\\s)${name}(\\s|$)`);
