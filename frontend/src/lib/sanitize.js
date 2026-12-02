import DOMPurify from 'dompurify';

/**
 * Elements that can execute code, load remote resources, or restyle the app.
 * Proofread/rewrite output should be readable text and basic formatting only.
 */
const FORBIDDEN_TAGS = [
	'audio',
	'base',
	'button',
	'canvas',
	'embed',
	'form',
	'iframe',
	'img',
	'input',
	'link',
	'meta',
	'object',
	'picture',
	'select',
	'source',
	'style',
	'svg',
	'template',
	'textarea',
	'track',
	'video',
];

/**
 * Attributes that could trigger navigation, requests, or styling outside the
 * app's own stylesheet.
 */
const FORBIDDEN_ATTRS = [
	'action',
	'formaction',
	'ping',
	'srcset',
	'srcdoc',
	'style',
	'target',
];

const CONFIG = {
	USE_PROFILES: { html: true },
	FORBID_TAGS: FORBIDDEN_TAGS,
	FORBID_ATTR: FORBIDDEN_ATTRS,
	ALLOW_DATA_ATTR: false,
};

/**
 * Remove scripting, remote-loading, and navigation vectors from model output
 * before it is rendered with {@html} or copied to the clipboard.
 *
 * @param {string} html Raw HTML returned by the model.
 * @return {string} Sanitized HTML safe to render in the WebView.
 */
export function sanitizeHtml( html ) {
	return DOMPurify.sanitize( String( html ?? '' ), CONFIG );
}
