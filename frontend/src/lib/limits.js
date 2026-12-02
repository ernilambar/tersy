/** Shortest accepted input, in trimmed characters. Short phrases such as
 * "its vs it's" corrections must pass. */
export const MIN_LENGTH = 2;

/** Longest accepted input. The model's context window is the real ceiling. */
export const MAX_LENGTH = 20000;

/**
 * Classify trimmed input against the length limits.
 *
 * @param {string} text Trimmed input text.
 * @return {'' | 'empty' | 'short' | 'long'} Validation issue, or empty when valid.
 */
export function inputLengthIssue( text ) {
	if ( ! text ) return 'empty';
	if ( text.length < MIN_LENGTH ) return 'short';
	if ( text.length > MAX_LENGTH ) return 'long';
	return '';
}
