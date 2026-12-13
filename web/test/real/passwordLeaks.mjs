// The forms a password can take on the wire: as typed, URL-encoded, and base64 or base64url
// (padded or not). A captured request that contains any of them leaked the password.

const BASE64_PADDING = /=+$/;

function base64UrlOf(base64) {
  return base64.replace(/\+/g, '-').replace(/\//g, '_');
}

/** Every encoded form of password that the check looks for. */
export function passwordForms(password) {
  const base64 = Buffer.from(password, 'utf8').toString('base64');
  const base64Url = base64UrlOf(base64);
  return {
    plain: password,
    urlEncoded: encodeURIComponent(password),
    base64,
    base64Unpadded: base64.replace(BASE64_PADDING, ''),
    base64Url,
    base64UrlUnpadded: base64Url.replace(BASE64_PADDING, ''),
  };
}

/** The captured requests that contain password in any form, each with the form that matched. */
export function passwordLeaks(requests, password) {
  const forms = Object.entries(passwordForms(password));
  return requests.flatMap((request) => forms
    .filter(([, form]) => request.text.includes(form))
    .map(([name]) => ({ method: request.method, url: request.url, form: name })));
}
