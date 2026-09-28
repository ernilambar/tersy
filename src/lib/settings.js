import { invoke } from '@tauri-apps/api/core';

const defaults = {
	endpoint: '',
	apiKey: '',
	model: '',
	hasApiKey: false,
};

export async function loadSettings() {
	try {
		return { ...defaults, ...(await invoke('get_settings')) };
	} catch {
		return { ...defaults };
	}
}

export async function saveSettings(settings) {
	await invoke('save_settings', { settings });
}
