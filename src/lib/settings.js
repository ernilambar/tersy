const STORAGE_KEY = 'nottify_settings';

const defaults = {
	apiUrl: '',
	username: '',
	password: '',
};

export function loadSettings() {
	try {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (raw) return { ...defaults, ...JSON.parse(raw) };
	} catch {}
	return { ...defaults };
}

export function saveSettings(settings) {
	localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
}
