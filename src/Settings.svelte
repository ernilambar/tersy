<script>
	import { saveSettings } from './lib/settings.js';

	let { settings, onSave, onClose } = $props();

	// Seed the form from the incoming settings. The modal is remounted on each
	// open, so this intentionally captures the initial values only. The stored
	// API key is never returned by the backend; leaving the field blank keeps it.
	// svelte-ignore state_referenced_locally
	let endpoint = $state(settings.endpoint);
	let apiKey = $state('');
	// svelte-ignore state_referenced_locally
	let model = $state(settings.model);
	let showApiKey = $state(false);
	let error = $state('');

	async function handleSave() {
		if (!endpoint.trim() || !model.trim()) {
			error = 'Endpoint and model are required.';
			return;
		}
		if (!apiKey.trim() && !settings.hasApiKey) {
			error = 'API key is required.';
			return;
		}
		const updated = {
			endpoint: endpoint.trim(),
			apiKey: apiKey.trim(),
			model: model.trim(),
		};
		await saveSettings(updated);
		onSave(updated);
	}

	function handleKeydown(e) {
		if (e.key === 'Escape') onClose();
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- Backdrop click dismisses the modal; Escape is already handled on the window. -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<div
	class="overlay"
	onclick={(e) => e.target === e.currentTarget && onClose()}
	role="dialog"
	aria-modal="true"
	aria-labelledby="settings-title"
	tabindex="-1"
>
	<div class="modal">
		<div class="modal-header">
			<h2 id="settings-title" class="modal-title">Settings</h2>
			<button class="close-btn" onclick={onClose} aria-label="Close settings">✕</button>
		</div>

		<div class="modal-body">
			<div class="field">
				<label for="endpoint">Endpoint URL</label>
				<input
					id="endpoint"
					class="input"
					type="url"
					bind:value={endpoint}
					placeholder="https://api.openai.com/v1"
					spellcheck="false"
				/>
				<p class="field-note">
					OpenAI-compatible API base URL. `/chat/completions` is appended automatically.
				</p>
			</div>

			<div class="field">
				<label for="api-key">API Key</label>
				<div class="password-wrap">
					<input
						id="api-key"
						class="input"
						type={showApiKey ? 'text' : 'password'}
						bind:value={apiKey}
						autocomplete="off"
						placeholder={settings.hasApiKey ? '••••••••••••' : 'sk-...'}
						spellcheck="false"
					/>
					<button
						type="button"
						class="toggle-btn"
						onclick={() => (showApiKey = !showApiKey)}
					>
						{showApiKey ? 'Hide' : 'Show'}
					</button>
				</div>
				<p class="field-note">
					Bearer token sent with each request. Most local servers accept any non-empty
					value. Leave blank to keep the stored key.
				</p>
			</div>

			<div class="field">
				<label for="model">Model</label>
				<input
					id="model"
					class="input"
					type="text"
					bind:value={model}
					placeholder="gpt-4o-mini"
					spellcheck="false"
				/>
				<p class="field-note">Model name, e.g. gpt-4o-mini, llama3.1, or your local model id.</p>
			</div>

			{#if error}
				<p class="form-error" role="alert">{error}</p>
			{/if}
		</div>

		<div class="modal-footer">
			<button type="button" class="btn btn-secondary" onclick={onClose}>Cancel</button>
			<button type="button" class="btn btn-primary" onclick={handleSave}>Save</button>
		</div>
	</div>
</div>

<style>
	.overlay {
		position: fixed;
		inset: 0;
		background: rgba(0, 0, 0, 0.5);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 9999;
		padding: 1rem;
	}

	.modal {
		background: var(--color-surface);
		border-radius: 6px;
		box-shadow: 0 4px 24px rgba(0, 0, 0, 0.15);
		width: 100%;
		max-width: 480px;
	}

	.modal-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 1.25rem 1.5rem 0;
	}

	.modal-title {
		margin: 0;
		font-size: 1rem;
		font-weight: 600;
	}

	.close-btn {
		background: none;
		border: none;
		cursor: pointer;
		padding: 0.25rem 0.4rem;
		color: var(--color-text-muted);
		font-size: 1rem;
		line-height: 1;
		border-radius: var(--radius);
	}

	.close-btn:hover {
		color: var(--color-text);
		background: var(--color-bg);
	}

	.modal-body {
		padding: 1.25rem 1.5rem;
	}

	.modal-footer {
		display: flex;
		justify-content: flex-end;
		gap: 0.75rem;
		padding: 0 1.5rem 1.5rem;
	}

	.field {
		margin-bottom: 1.25rem;
	}

	.field:last-of-type {
		margin-bottom: 0;
	}

	.field label {
		display: block;
		font-weight: 600;
		font-size: 13px;
		margin-bottom: 0.35rem;
	}

	.field-note {
		margin: 0.35rem 0 0;
		font-size: 12px;
		color: var(--color-text-muted);
	}

	.input {
		width: 100%;
		padding: 0.5rem 0.625rem;
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		font-size: 13px;
		font-family: inherit;
		color: var(--color-text);
		background: var(--color-surface);
	}

	.input:focus {
		outline: none;
		border-color: var(--color-primary);
		box-shadow: 0 0 0 1px var(--color-primary);
	}

	.password-wrap {
		display: flex;
	}

	.password-wrap .input {
		border-radius: var(--radius) 0 0 var(--radius);
		border-right: none;
	}

	.toggle-btn {
		padding: 0 0.75rem;
		border: 1px solid var(--color-border);
		border-left: none;
		border-radius: 0 var(--radius) var(--radius) 0;
		background: var(--color-bg);
		font-size: 12px;
		font-family: inherit;
		color: var(--color-text-muted);
		cursor: pointer;
		white-space: nowrap;
	}

	.toggle-btn:hover {
		color: var(--color-text);
	}

	.form-error {
		margin: 0.75rem 0 0;
		font-size: 13px;
		color: var(--color-error);
	}

	.btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		padding: 0.5rem 1rem;
		border: 1px solid transparent;
		border-radius: var(--radius);
		font-size: 13px;
		font-weight: 500;
		font-family: inherit;
		cursor: pointer;
		transition: all 0.15s;
	}

	.btn-primary {
		background: var(--color-primary);
		color: #fff;
		border-color: var(--color-primary);
	}

	.btn-primary:hover {
		background: var(--color-primary-hover);
		border-color: var(--color-primary-hover);
	}

	.btn-secondary {
		background: var(--color-surface);
		color: var(--color-text);
		border-color: var(--color-border);
	}

	.btn-secondary:hover {
		background: var(--color-bg);
	}
</style>
