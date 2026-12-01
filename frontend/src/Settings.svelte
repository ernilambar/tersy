<script>
	import { onMount } from 'svelte';
	import { saveSettings, listModels, testConnection } from './lib/settings.js';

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

	/** Model IDs advertised by the endpoint, plus the combobox's transient state. */
	let models = $state([]);
	let modelsLoading = $state(false);
	let modelsError = $state('');
	let listOpen = $state(false);
	let activeIndex = $state(-1);

	let testing = $state(false);
	/** @type {{ ok: boolean, message: string } | null} */
	let testResult = $state(null);

	/** @type {HTMLDivElement | undefined} */
	let comboboxEl = $state();

	const MAX_SUGGESTIONS = 100;

	const filteredModels = $derived.by(() => {
		const query = model.trim().toLowerCase();
		if (!query) return models;
		return models.filter((id) => id.toLowerCase().includes(query));
	});
	const visibleModels = $derived(filteredModels.slice(0, MAX_SUGGESTIONS));
	const hiddenModelCount = $derived(Math.max(0, filteredModels.length - MAX_SUGGESTIONS));
	const canLoadModels = $derived(Boolean(endpoint.trim()) && !modelsLoading);

	onMount(() => {
		if (endpoint.trim() && settings.hasApiKey) loadModels({ silent: true });
	});

	/**
	 * Fetch model IDs from the endpoint. Form values win over stored ones, so a
	 * not-yet-saved endpoint or key is still usable here.
	 *
	 * @param {Object} [options]
	 * @param {boolean} [options.silent] Suppress the inline error (used on mount).
	 * @param {boolean} [options.open] Open the suggestion list after loading.
	 */
	async function loadModels({ silent = false, open = false } = {}) {
		if (!endpoint.trim() || modelsLoading) return;
		modelsLoading = true;
		if (!silent) modelsError = '';
		try {
			const ids = await listModels({ endpoint: endpoint.trim(), apiKey: apiKey.trim() });
			models = ids;
			modelsError = '';
			if (open && ids.length) listOpen = true;
		} catch (err) {
			if (!silent) modelsError = typeof err === 'string' ? err : 'Could not load models.';
		} finally {
			modelsLoading = false;
		}
	}

	function selectModel(id) {
		model = id;
		listOpen = false;
		activeIndex = -1;
	}

	function handleModelInput() {
		testResult = null;
		if (!models.length) return;
		listOpen = true;
		activeIndex = -1;
	}

	function handleModelKeydown(e) {
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			if (!listOpen) {
				listOpen = visibleModels.length > 0;
				return;
			}
			if (visibleModels.length) {
				activeIndex = Math.min(activeIndex + 1, visibleModels.length - 1);
			}
		} else if (e.key === 'ArrowUp') {
			if (!listOpen || !visibleModels.length) return;
			e.preventDefault();
			activeIndex = Math.max(activeIndex - 1, -1);
		} else if (e.key === 'Enter') {
			if (!listOpen) return;
			e.preventDefault();
			if (activeIndex >= 0 && visibleModels[activeIndex]) {
				selectModel(visibleModels[activeIndex]);
			} else {
				listOpen = false;
			}
		} else if (e.key === 'Tab') {
			listOpen = false;
		}
	}

	function handleEndpointInput() {
		testResult = null;
		models = [];
		modelsError = '';
		listOpen = false;
	}

	/** Close the suggestion list when a click lands outside the combobox. */
	function handleWindowClick(e) {
		if (listOpen && comboboxEl && !comboboxEl.contains(e.target)) {
			listOpen = false;
		}
	}

	function validateConnection() {
		if (!endpoint.trim() || !model.trim()) {
			error = 'Endpoint and model are required.';
			return false;
		}
		if (!apiKey.trim() && !settings.hasApiKey) {
			error = 'API key is required.';
			return false;
		}
		return true;
	}

	async function handleTest() {
		error = '';
		testResult = null;
		if (!validateConnection()) return;
		testing = true;
		try {
			testResult = await testConnection({
				endpoint: endpoint.trim(),
				apiKey: apiKey.trim(),
				model: model.trim(),
			});
		} catch (err) {
			testResult = { ok: false, message: typeof err === 'string' ? err : 'Test failed.' };
		} finally {
			testing = false;
		}
	}

	async function handleSave() {
		error = '';
		if (!validateConnection()) return;
		const updated = {
			endpoint: endpoint.trim(),
			apiKey: apiKey.trim(),
			model: model.trim(),
		};
		await saveSettings(updated);
		onSave(updated);
	}

	function handleKeydown(e) {
		if (e.key !== 'Escape') return;
		if (listOpen) {
			listOpen = false;
			return;
		}
		onClose();
	}
</script>

<svelte:window onkeydown={handleKeydown} onclick={handleWindowClick} />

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
					oninput={handleEndpointInput}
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
						oninput={() => (testResult = null)}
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
				<div class="combobox" bind:this={comboboxEl}>
					<div class="model-row">
						<input
							id="model"
							class="input"
							type="text"
							bind:value={model}
							placeholder="gpt-4o-mini"
							spellcheck="false"
							autocomplete="off"
							role="combobox"
							aria-expanded={listOpen}
							aria-controls="model-list"
							aria-autocomplete="list"
							aria-activedescendant={activeIndex >= 0
								? `model-option-${activeIndex}`
								: undefined}
							oninput={handleModelInput}
							onfocus={() => {
								if (models.length) listOpen = true;
							}}
							onkeydown={handleModelKeydown}
						/>
						<button
							type="button"
							class="load-btn"
							disabled={!canLoadModels}
							onclick={() => loadModels({ open: true })}
						>
							{modelsLoading ? 'Loading…' : models.length ? 'Refresh' : 'Load'}
						</button>
					</div>

					{#if listOpen && visibleModels.length}
						<ul id="model-list" class="model-list" role="listbox" aria-label="Available models">
							{#each visibleModels as id, i (id)}
								<li
									id={`model-option-${i}`}
									class="model-option"
									class:model-option--active={i === activeIndex}
									role="option"
									aria-selected={i === activeIndex}
									onmousedown={(e) => e.preventDefault()}
									onclick={() => selectModel(id)}
								>
									{id}
								</li>
							{/each}
							{#if hiddenModelCount}
								<li class="model-list-more" role="presentation">
									{hiddenModelCount} more — keep typing to narrow
								</li>
							{/if}
						</ul>
					{/if}
				</div>

				{#if modelsError}
					<p class="field-note field-note--error" role="alert">{modelsError}</p>
				{:else if models.length}
					<p class="field-note">
						{models.length} models available from the endpoint. Pick one or type an ID.
					</p>
				{:else}
					<p class="field-note">
						Load models from the endpoint, or type an ID, e.g. gpt-4o-mini or llama3.1.
					</p>
				{/if}
			</div>

			{#if error}
				<p class="form-error" role="alert">{error}</p>
			{/if}

			{#if testResult}
				<p
					class="form-status"
					class:form-status--ok={testResult.ok}
					class:form-status--error={!testResult.ok}
					role="status"
				>
					{testResult.message}
				</p>
			{/if}
		</div>

		<div class="modal-footer">
			<button type="button" class="btn btn-secondary" disabled={testing} onclick={handleTest}>
				{testing ? 'Testing…' : 'Test connection'}
			</button>
			<div class="footer-actions">
				<button type="button" class="btn btn-secondary" onclick={onClose}>Cancel</button>
				<button type="button" class="btn btn-primary" onclick={handleSave}>Save</button>
			</div>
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
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0 1.5rem 1.5rem;
	}

	.footer-actions {
		display: flex;
		gap: 0.75rem;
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

	.field-note--error {
		color: var(--color-error);
	}

	.combobox {
		position: relative;
	}

	.model-row {
		display: flex;
	}

	.model-row .input {
		flex: 1 1 auto;
		min-width: 0;
		border-radius: var(--radius) 0 0 var(--radius);
		border-right: none;
	}

	.load-btn {
		flex-shrink: 0;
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

	.load-btn:hover:not(:disabled) {
		color: var(--color-text);
	}

	.load-btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.model-list {
		position: absolute;
		top: calc(100% + 2px);
		left: 0;
		right: 0;
		z-index: 20;
		margin: 0;
		padding: 0.25rem 0;
		list-style: none;
		max-height: 220px;
		overflow-y: auto;
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
	}

	.model-option {
		padding: 0.4rem 0.625rem;
		font-size: 13px;
		cursor: pointer;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.model-option:hover,
	.model-option--active {
		background: var(--color-bg);
	}

	.model-list-more {
		padding: 0.4rem 0.625rem;
		font-size: 12px;
		font-style: italic;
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

	.form-status {
		margin: 0.75rem 0 0;
		font-size: 13px;
		line-height: 1.4;
		word-break: break-word;
	}

	.form-status--ok {
		color: var(--color-success);
	}

	.form-status--error {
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
