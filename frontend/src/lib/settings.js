import { NotaService } from '../../bindings/github.com/ernilambar/nota/index.js';

const defaults = {
	endpoint: '',
	apiKey: '',
	model: '',
	theme: 'system',
	customInstructions: '',
	emailGreeting: 'Hi,',
	emailSignOff: 'Regards,',
	hasApiKey: false,
};

export async function loadSettings() {
	try {
		return { ...defaults, ...(await NotaService.GetSettings()) };
	} catch {
		return { ...defaults };
	}
}

export async function saveSettings(settings) {
	await NotaService.SaveSettings(settings);
}

/**
 * Fetch the model IDs advertised by the configured endpoint (`GET /models`).
 *
 * @param {Object} [params] Optional connection overrides from the settings form.
 * @param {string} [params.endpoint] Base URL; falls back to the stored value.
 * @param {string} [params.apiKey] Bearer token; falls back to the stored value.
 * @return {Promise<string[]>} Sorted, unique model IDs.
 */
export async function listModels(params = {}) {
	const ids = await NotaService.ListModels(params);
	return Array.isArray(ids) ? ids : [];
}

/**
 * Send a minimal request to confirm the endpoint, key, and model ID work.
 *
 * @param {Object} [params] Connection values from the settings form.
 * @param {string} [params.endpoint] Base URL; falls back to the stored value.
 * @param {string} [params.apiKey] Bearer token; falls back to the stored value.
 * @param {string} [params.model] Model ID; falls back to the stored value.
 * @return {Promise<{ ok: boolean, message: string }>} Test outcome.
 */
export async function testConnection(params = {}) {
	return await NotaService.TestConnection(params);
}
