<script>
	import { tick } from 'svelte';
	import { saveSettings, listModels, testConnection } from './lib/settings.js';

	const SECTIONS = [
		{ id: 'connection', label: 'Connection' },
		{ id: 'writing', label: 'Writing' },
		{ id: 'appearance', label: 'Appearance' },
	];

	let { settings, onSave, onClose } = $props();

	// Seed the form from the incoming settings. The page is remounted on each
	// open, so this intentionally captures the initial values only. The stored
	// API key is never returned by the backend; leaving the field blank keeps it.
	// svelte-ignore state_referenced_locally
	let endpoint = $state(settings.endpoint);
	let apiKey = $state('');
	// svelte-ignore state_referenced_locally
	let model = $state(settings.model);
	// svelte-ignore state_referenced_locally
	let theme = $state(settings.theme === 'light' || settings.theme === 'dark' ? settings.theme : 'system');
	// svelte-ignore state_referenced_locally
	let customInstructions = $state(settings.customInstructions ?? '');
	// svelte-ignore state_referenced_locally
	let emailGreeting = $state(settings.emailGreeting ?? 'Hi,');
	// svelte-ignore state_referenced_locally
	let emailSignOff = $state(settings.emailSignOff ?? 'Regards,');
	let showApiKey = $state(false);
	let error = $state('');

	/** Active settings section shown in the detail pane. */
	let section = $state('connection');
	/** @type {HTMLElement | undefined} */
	let sectionNavEl = $state();
	/** @type {HTMLElement | undefined} */
	let paneEl = $state();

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
	/** @type {HTMLInputElement | undefined} */
	let modelInputEl = $state();

	const MAX_SUGGESTIONS = 100;

	const filteredModels = $derived.by(() => {
		const query = model.trim().toLowerCase();
		if (!query) return models;
		return models.filter((id) => id.toLowerCase().includes(query));
	});
	const visibleModels = $derived(filteredModels.slice(0, MAX_SUGGESTIONS));
	let hiddenModelCount = $derived(Math.max(0, filteredModels.length - MAX_SUGGESTIONS));
	const canFetchModels = $derived(Boolean(endpoint.trim()));

	/** Endpoint/key pair the current list was fetched for, so focus does not refetch. */
	let modelsFor = '';

	/**
	 * Fetch model IDs from the endpoint unless they are already cached for this
	 * endpoint/key pair. Runs lazily on model-field focus and after a successful
	 * connection test; a failed fetch is non-blocking.
	 */
	async function ensureModels() {
		if (!canFetchModels || modelsLoading) return;
		const key = `${endpoint.trim()}\n${apiKey.trim()}`;
		if (modelsFor === key) return;
		modelsLoading = true;
		modelsError = '';
		try {
			const ids = await listModels({ endpoint: endpoint.trim(), apiKey: apiKey.trim() });
			// Drop the response if the endpoint or key changed while it was in flight.
			if (`${endpoint.trim()}\n${apiKey.trim()}` !== key) return;
			models = ids;
			modelsFor = key;
		} catch (err) {
			if (`${endpoint.trim()}\n${apiKey.trim()}` !== key) return;
			models = [];
			modelsFor = '';
			modelsError = typeof err === 'string' ? err : 'Could not load models.';
		} finally {
			modelsLoading = false;
		}
	}

	async function handleModelFocus() {
		if (models.length) {
			listOpen = true;
			return;
		}
		await ensureModels();
		if (models.length) listOpen = true;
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
		} else if (e.key === 'Escape') {
			if (listOpen) {
				e.preventDefault();
				e.stopPropagation();
				listOpen = false;
			}
		} else if (e.key === 'Tab') {
			listOpen = false;
		}
	}

	function invalidateConnection() {
		testResult = null;
		models = [];
		modelsFor = '';
		modelsError = '';
		listOpen = false;
	}

	function handleEndpointInput() {
		invalidateConnection();
	}

	function handleApiKeyInput() {
		invalidateConnection();
	}

	/** Close the suggestion list when a click lands outside the combobox. */
	function handleWindowClick(e) {
		if (listOpen && comboboxEl && !comboboxEl.contains(e.target)) {
			listOpen = false;
		}
	}

	function handleKeydown(e) {
		if (e.key === 'Escape') onClose();
	}

	/** Switch panes, close any open model list, and return the pane to the top. */
	async function selectSection(id) {
		if (section === id) return;
		section = id;
		listOpen = false;
		await tick();
		paneEl?.scrollTo({ top: 0 });
	}

	/** Arrow keys, Home, and End move between the rail's tabs. */
	function handleSectionKeydown(e) {
		const current = SECTIONS.findIndex((item) => item.id === section);
		let next = -1;
		if (e.key === 'ArrowDown' || e.key === 'ArrowRight') {
			next = (current + 1) % SECTIONS.length;
		} else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') {
			next = (current - 1 + SECTIONS.length) % SECTIONS.length;
		} else if (e.key === 'Home') {
			next = 0;
		} else if (e.key === 'End') {
			next = SECTIONS.length - 1;
		}
		if (next < 0) return;
		e.preventDefault();
		section = SECTIONS[next].id;
		listOpen = false;
		sectionNavEl?.querySelectorAll('[role="tab"]')[next]?.focus();
		paneEl?.scrollTo({ top: 0 });
	}

	function validateEndpoint() {
		if (!endpoint.trim()) {
			error = 'Endpoint URL is required.';
			return false;
		}
		return true;
	}

	function validateConnection() {
		if (!validateEndpoint()) return false;
		if (!model.trim()) {
			error = 'Model is required.';
			return false;
		}
		return true;
	}

	async function handleTest() {
		error = '';
		testResult = null;
		if (!validateEndpoint()) return;
		testing = true;
		try {
			testResult = await testConnection({
				endpoint: endpoint.trim(),
				apiKey: apiKey.trim(),
				model: model.trim(),
			});
		} catch (err) {
			testResult = { ok: false, message: typeof err === 'string' ? err : 'Test failed.' };
		}
		if (testResult?.ok) {
			await ensureModels();
			// A model-less test validated the endpoint and fetched the list;
			// send the user straight to picking a model.
			if (!model.trim() && models.length) modelInputEl?.focus();
		}
		testing = false;
	}

	async function handleSave() {
		error = '';
		if (!validateConnection()) return;
		const updated = {
			endpoint: endpoint.trim(),
			apiKey: apiKey.trim(),
			model: model.trim(),
			theme,
			customInstructions,
			emailGreeting,
			emailSignOff,
		};
		try {
			await saveSettings(updated);
		} catch (err) {
			error = err?.message || String(err);
			return;
		}
		onSave(updated);
	}
</script>

<svelte:window onclick={handleWindowClick} onkeydown={handleKeydown} />

<div class="page">
	<header class="page-header">
		<h1 id="settings-title" class="page-title">Settings</h1>
	</header>

	<div
		class="settings-rail"
		role="tablist"
		aria-orientation="vertical"
		aria-label="Settings sections"
		bind:this={sectionNavEl}
	>
		{#each SECTIONS as item (item.id)}
			<button
				type="button"
				class="rail-item"
				class:rail-item--active={section === item.id}
				role="tab"
				id={`settings-tab-${item.id}`}
				aria-controls={section === item.id ? `settings-panel-${item.id}` : undefined}
				aria-selected={section === item.id}
				tabindex={section === item.id ? 0 : -1}
				onclick={() => selectSection(item.id)}
				onkeydown={handleSectionKeydown}
			>
				{item.label}
			</button>
		{/each}
	</div>

	<main class="settings-pane" bind:this={paneEl}>
		{#if section === 'connection'}
			<div
				id="settings-panel-connection"
				class="pane"
				role="tabpanel"
				aria-labelledby="settings-tab-connection"
				tabindex="0"
			>
				<h2 class="pane-title">Connection</h2>
				<p class="pane-description">Endpoint, credentials, and model.</p>

				<div class="group">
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
						<label for="api-key">API Key (optional)</label>
						<div class="password-wrap">
							<input
								id="api-key"
								class="input"
								type={showApiKey ? 'text' : 'password'}
								bind:value={apiKey}
								autocomplete="off"
								placeholder={settings.hasApiKey ? '••••••••••••' : 'sk-...'}
								spellcheck="false"
								oninput={handleApiKeyInput}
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
							Bearer token sent with each request when set. Leave blank to use the stored key,
							or when the server needs no key.
						</p>
					</div>

					<div class="field">
						<label for="model">Model</label>
						<div class="combobox" bind:this={comboboxEl}>
							<input
								id="model"
								class="input"
								type="text"
								bind:this={modelInputEl}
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
								onfocus={handleModelFocus}
								onkeydown={handleModelKeydown}
							/>

							{#if listOpen && visibleModels.length}
								<ul
									id="model-list"
									class="model-list"
									role="listbox"
									aria-label="Available models"
								>
									{#each visibleModels as id, i (id)}
										<!-- Keyboard selection is handled on the input via aria-activedescendant. -->
										<!-- svelte-ignore a11y_click_events_have_key_events -->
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
							<p class="field-note">{modelsError} You can still type an ID.</p>
						{:else if modelsLoading}
							<p class="field-note">Loading available models…</p>
						{:else if models.length}
							<p class="field-note">
								{models.length} models available. Pick one or type an ID.
							</p>
						{:else if !canFetchModels}
							<p class="field-note">
								Set the endpoint to load available models, or type an ID.
							</p>
						{:else}
							<p class="field-note">
								Type an ID, or focus the field to load the endpoint's model list.
							</p>
						{/if}
					</div>
				</div>

				<div class="test-row">
					<button
						type="button"
						class="btn btn-secondary"
						disabled={testing}
						onclick={handleTest}
					>
						{#if testing}<span class="spinner" aria-hidden="true"></span>{/if}
						{testing ? 'Testing…' : 'Test connection'}
					</button>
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
			</div>
		{:else if section === 'writing'}
			<div
				id="settings-panel-writing"
				class="pane"
				role="tabpanel"
				aria-labelledby="settings-tab-writing"
				tabindex="0"
			>
				<h2 class="pane-title">Writing</h2>
				<p class="pane-description">Instructions and email defaults.</p>

				<div class="group">
					<div class="field">
						<label for="custom-instructions">Custom instructions</label>
						<textarea
							id="custom-instructions"
							class="input textarea"
							rows="3"
							maxlength="2000"
							bind:value={customInstructions}
							placeholder="Language, spelling, slang policy, or house style."
						></textarea>
						<p class="field-note">
							Applied in every mode. They override style and wording, but never the output
							format. {customInstructions.length.toLocaleString()}/2,000 characters.
						</p>
					</div>

					<div class="field">
						<label for="email-greeting">Email greeting</label>
						<input
							id="email-greeting"
							class="input"
							type="text"
							bind:value={emailGreeting}
							placeholder="Hi,"
						/>
						<p class="field-note">
							Exact first line of every email. Leave blank to let the model choose one.
						</p>
					</div>

					<div class="field">
						<label for="email-sign-off">Email sign-off</label>
						<textarea
							id="email-sign-off"
							class="input textarea"
							rows="3"
							bind:value={emailSignOff}
							placeholder={'Regards,\nSam'}
						></textarea>
						<p class="field-note">
							Exact closing lines of every email; put your name here if you want one. Leave
							blank to let the model choose.
						</p>
					</div>
				</div>
			</div>
		{:else}
			<div
				id="settings-panel-appearance"
				class="pane"
				role="tabpanel"
				aria-labelledby="settings-tab-appearance"
				tabindex="0"
			>
				<h2 class="pane-title">Appearance</h2>
				<p class="pane-description">Theme and display.</p>

				<div class="group">
					<div class="field">
						<label for="theme">Theme</label>
						<select id="theme" class="select" bind:value={theme}>
							<option value="system">System</option>
							<option value="light">Light</option>
							<option value="dark">Dark</option>
						</select>
						<p class="field-note">System follows your macOS appearance.</p>
					</div>
				</div>
			</div>
		{/if}
	</main>

	<footer class="page-footer">
		<div class="page-footer-inner">
			{#if error}
				<p class="form-status form-status--error" role="alert">{error}</p>
			{/if}
			<div class="footer-actions">
				<button type="button" class="btn btn-secondary" onclick={onClose}>Cancel</button>
				<button type="button" class="btn btn-primary" onclick={handleSave}>Save</button>
			</div>
		</div>
	</footer>
</div>

<style>
	.page {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: 176px minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr) auto;
	}

	.page-header {
		grid-column: 1 / -1;
		grid-row: 1;
		display: flex;
		align-items: center;
		height: 49px;
		padding: 0 1.5rem;
		border-bottom: 1px solid var(--color-hairline);
	}

	.page-title {
		margin: 0;
		font-size: 13px;
		font-weight: 600;
	}

	.settings-rail {
		grid-column: 1;
		grid-row: 2;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 0.75rem;
		border-right: 1px solid var(--color-hairline);
		overflow-y: auto;
	}

	.rail-item {
		display: flex;
		align-items: center;
		height: 30px;
		padding: 0 0.625rem;
		border: none;
		border-radius: var(--radius-sm);
		background: transparent;
		color: var(--color-text-muted);
		font-family: inherit;
		font-size: 13px;
		font-weight: 500;
		text-align: left;
		cursor: pointer;
		transition:
			background-color 0.15s var(--ease),
			color 0.15s var(--ease);
	}

	.rail-item:hover {
		background: var(--color-control);
		color: var(--color-text);
	}

	.rail-item--active {
		background: var(--color-control);
		color: var(--color-text);
		font-weight: 600;
	}

	.rail-item:focus-visible {
		outline: none;
		box-shadow: 0 0 0 3px var(--color-focus);
	}

	.settings-pane {
		grid-column: 2;
		grid-row: 2;
		min-height: 0;
		overflow-y: auto;
		padding: 1.5rem;
	}

	.pane {
		width: 100%;
		max-width: 600px;
		margin: 0 auto;
	}

	.pane-title {
		margin: 0;
		font-size: 15px;
		font-weight: 600;
	}

	.pane-description {
		margin: 0.2rem 0 1.25rem;
		font-size: 12px;
		color: var(--color-text-muted);
	}

	.group {
		border-radius: var(--radius-lg);
		background: var(--color-bg-subtle);
		box-shadow: inset 0 0 0 1px var(--color-hairline);
	}

	.field {
		padding: 0.875rem 1rem;
	}

	.field + .field {
		border-top: 1px solid var(--color-hairline);
	}

	.field label {
		display: block;
		margin-bottom: 0.4rem;
		font-weight: 500;
	}

	.field-note {
		margin: 0.4rem 0 0;
		font-size: 12px;
		color: var(--color-text-muted);
	}

	.test-row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-top: 0.875rem;
	}

	.test-row .form-status {
		margin: 0;
		font-size: 12px;
	}

	.combobox {
		position: relative;
	}

	.textarea {
		height: auto;
		min-height: 66px;
		padding: 0.5rem 0.625rem;
		line-height: 1.45;
		resize: vertical;
	}

	.password-wrap {
		display: flex;
		gap: 0.5rem;
	}

	.password-wrap .input {
		flex: 1 1 auto;
		min-width: 0;
	}

	.toggle-btn {
		flex-shrink: 0;
		min-width: 4.5rem;
		height: 30px;
		padding: 0 0.75rem;
		border: none;
		border-radius: var(--radius-sm);
		background: var(--color-control);
		color: var(--color-text);
		font-size: 12px;
		font-family: inherit;
		cursor: pointer;
		white-space: nowrap;
		transition: background-color 0.15s var(--ease);
	}

	.toggle-btn:hover {
		background: var(--color-control-hover);
	}

	.toggle-btn:focus-visible {
		outline: none;
		box-shadow: 0 0 0 3px var(--color-focus);
	}

	.model-list {
		position: absolute;
		top: calc(100% + 4px);
		left: 0;
		right: 0;
		z-index: 20;
		margin: 0;
		padding: 0.3rem;
		list-style: none;
		max-height: 240px;
		overflow-y: auto;
		background: var(--color-bg-elevated);
		border-radius: var(--radius);
		box-shadow: var(--shadow-float);
	}

	.model-option {
		padding: 0.35rem 0.55rem;
		border-radius: 5px;
		cursor: pointer;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.model-option:hover {
		background: var(--color-control);
	}

	.model-option--active,
	.model-option--active:hover {
		background: var(--color-primary);
		color: #fff;
	}

	.model-list-more {
		padding: 0.35rem 0.55rem;
		font-size: 12px;
		color: var(--color-text-muted);
	}

	.form-status {
		margin: 0.875rem 0.25rem 0;
		line-height: 1.4;
		word-break: break-word;
	}

	.form-status--ok {
		color: var(--color-success);
	}

	.form-status--error {
		color: var(--color-error);
	}

	.page-footer {
		grid-column: 1 / -1;
		grid-row: 3;
		border-top: 1px solid var(--color-hairline);
		padding: 0.75rem 1.5rem;
	}

	.page-footer-inner {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 0.75rem;
		width: 100%;
	}

	.page-footer .form-status {
		margin: 0 auto 0 0;
	}

	.footer-actions {
		display: flex;
		gap: 0.5rem;
	}
</style>
