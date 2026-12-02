<script>
	import { tick } from 'svelte';
	import { saveSettings, listModels, testConnection } from './lib/settings.js';

	const SECTIONS = [
		{ id: 'connection', label: 'Connection' },
		{ id: 'writing', label: 'Writing' },
		{ id: 'appearance', label: 'Appearance' },
	];

	const THEMES = [
		{ value: 'system', label: 'System' },
		{ value: 'light', label: 'Light' },
		{ value: 'dark', label: 'Dark' },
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
		{#if error}
			<p class="header-status" role="alert">{error}</p>
		{/if}
		<div class="header-actions">
			<button type="button" class="btn btn-ghost" onclick={onClose}>Cancel</button>
			<button type="button" class="btn btn-primary" onclick={handleSave}>Save</button>
		</div>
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
				{#if item.id === 'connection'}
					<svg class="rail-icon" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
						<path d="M9 2v5M15 2v5M6 7h12v3a6 6 0 0 1-12 0Z" />
						<path d="M12 16v6" />
					</svg>
				{:else if item.id === 'writing'}
					<svg class="rail-icon" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
						<path d="M4 20h4L19 9l-4-4L4 16v4Z" />
						<path d="M13 5l4 4" />
					</svg>
				{:else}
					<svg class="rail-icon" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
						<circle cx="12" cy="12" r="4" />
						<path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M19.1 4.9l-1.4 1.4M6.3 17.7l-1.4 1.4" />
					</svg>
				{/if}
				<span>{item.label}</span>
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
				<p class="section-label">Server</p>

				<div class="row">
					<div class="row-label">
						<label for="endpoint">Endpoint</label>
						<p class="field-note">
							OpenAI-compatible base URL. `/chat/completions` is appended automatically.
						</p>
					</div>
					<div class="row-control">
						<input
							id="endpoint"
							class="input"
							type="url"
							bind:value={endpoint}
							placeholder="https://api.openai.com/v1"
							spellcheck="false"
							oninput={handleEndpointInput}
						/>
					</div>
				</div>

				<div class="row">
					<div class="row-label">
						<label for="api-key">API key</label>
						<p class="field-note">
							Bearer token sent with each request when set. Leave blank to use the stored key,
							or when the server needs no key.
						</p>
					</div>
					<div class="row-control">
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
					</div>
				</div>

				<div class="row">
					<div class="row-label">
						<label for="model">Model</label>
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
					<div class="row-control">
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
					</div>
				</div>

				<div class="row">
					<div class="row-label"></div>
					<div class="row-control test-control">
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
						<button
							type="button"
							class="btn btn-secondary"
							disabled={testing}
							onclick={handleTest}
						>
							{#if testing}<span class="spinner" aria-hidden="true"></span>{/if}
							{testing ? 'Testing…' : 'Test connection'}
						</button>
					</div>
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
				<p class="section-label">Writing</p>

				<div class="row">
					<div class="row-label">
						<label for="custom-instructions">Custom instructions</label>
						<p class="field-note">
							Applied in every mode. They override style and wording, but never the output
							format. {customInstructions.length.toLocaleString()}/2,000 characters.
						</p>
					</div>
					<div class="row-control">
						<textarea
							id="custom-instructions"
							class="input textarea"
							rows="3"
							maxlength="2000"
							bind:value={customInstructions}
							placeholder="Language, spelling, slang policy, or house style."
						></textarea>
					</div>
				</div>

				<p class="section-label section-label--spaced">Email defaults</p>

				<div class="row">
					<div class="row-label">
						<label for="email-greeting">Email greeting</label>
						<p class="field-note">
							Exact first line of every email. Leave blank to let the model choose one.
						</p>
					</div>
					<div class="row-control">
						<input
							id="email-greeting"
							class="input"
							type="text"
							bind:value={emailGreeting}
							placeholder="Hi,"
						/>
					</div>
				</div>

				<div class="row">
					<div class="row-label">
						<label for="email-sign-off">Email sign-off</label>
						<p class="field-note">
							Exact closing lines of every email; put your name here if you want one. Leave
							blank to let the model choose.
						</p>
					</div>
					<div class="row-control">
						<textarea
							id="email-sign-off"
							class="input textarea"
							rows="3"
							bind:value={emailSignOff}
							placeholder={'Regards,\nSam'}
						></textarea>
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
				<p class="section-label">Appearance</p>

				<div class="row">
					<div class="row-label">
						<span id="theme-label" class="row-title">Theme</span>
						<p class="field-note">System follows your macOS appearance.</p>
					</div>
					<div class="row-control">
						<div class="segmented" role="radiogroup" aria-labelledby="theme-label">
							{#each THEMES as item (item.value)}
								<label class="segment">
									<input
										class="sr-only"
										type="radio"
										name="settings-theme"
										value={item.value}
										bind:group={theme}
									/>
									<span>{item.label}</span>
								</label>
							{/each}
						</div>
					</div>
				</div>
			</div>
		{/if}
	</main>
</div>

<style>
	.page {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: 208px minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
	}

	.page-header {
		grid-column: 1 / -1;
		grid-row: 1;
		display: flex;
		align-items: center;
		gap: 0.75rem;
		height: 44px;
		padding: 0 1rem 0 1.25rem;
		border-bottom: 1px solid var(--color-hairline);
	}

	.page-title {
		margin: 0 auto 0 0;
		font-size: 15px;
		font-weight: 600;
		white-space: nowrap;
	}

	.header-status {
		margin: 0;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 12px;
		color: var(--color-error);
	}

	.header-actions {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.header-actions .btn {
		height: 26px;
	}

	.settings-rail {
		grid-column: 1;
		grid-row: 2;
		display: flex;
		flex-direction: column;
		gap: 1px;
		padding: 0.5rem;
		background: var(--color-bg-subtle);
		border-right: 1px solid var(--color-hairline);
		overflow-y: auto;
	}

	.rail-item {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		width: 100%;
		height: 28px;
		padding: 0 0.5rem;
		border: none;
		border-radius: 6px;
		background: transparent;
		color: var(--color-text-muted);
		font-family: inherit;
		font-size: 13px;
		font-weight: 400;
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
		background: var(--color-control-hover);
		color: var(--color-text);
		font-weight: 500;
	}

	.rail-icon {
		flex-shrink: 0;
		color: var(--color-text-faint);
	}

	.rail-item--active .rail-icon {
		color: var(--color-primary);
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
		padding: 1.25rem 1.5rem 2rem;
	}

	.pane {
		width: 100%;
		max-width: 760px;
	}

	.section-label {
		margin: 0;
		font-size: 10.5px;
		font-weight: 600;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-muted);
	}

	.section-label--spaced {
		margin-top: 1.75rem;
	}

	.row {
		display: grid;
		grid-template-columns: 240px minmax(0, 1fr);
		gap: 0 1.25rem;
		align-items: center;
		min-height: 44px;
		padding: 0.5rem 0;
	}

	.row + .row {
		border-top: 1px solid var(--color-hairline);
	}

	.row-label {
		min-width: 0;
	}

	.row-label label,
	.row-title {
		display: block;
		font-weight: 500;
	}

	.field-note {
		margin: 0.15rem 0 0;
		font-size: 11px;
		line-height: 1.4;
		color: var(--color-text-muted);
	}

	.row-control {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 0.5rem;
		min-width: 0;
	}

	.row-control .input {
		width: min(100%, 388px);
	}

	.row-control .combobox,
	.row-control .password-wrap {
		width: min(100%, 388px);
	}

	.row-control .textarea {
		width: 100%;
	}

	.test-control {
		min-height: 28px;
		flex-wrap: wrap;
	}

	.test-control .btn {
		margin-left: auto;
	}

	.test-control .form-status {
		margin: 0;
		font-size: 11.5px;
		text-align: left;
	}

	.combobox {
		position: relative;
	}

	.textarea {
		height: auto;
		min-height: 58px;
		padding: 0.4rem 0.55rem;
		line-height: 1.45;
		resize: vertical;
	}

	.password-wrap {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.password-wrap .input {
		flex: 1 1 auto;
		min-width: 0;
		width: 100%;
	}

	.toggle-btn {
		flex-shrink: 0;
		padding: 0 0.25rem;
		border: none;
		border-radius: 4px;
		background: none;
		color: var(--color-primary);
		font-size: 12px;
		font-family: inherit;
		cursor: pointer;
		white-space: nowrap;
	}

	.toggle-btn:hover {
		text-decoration: underline;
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
		margin: 0.5rem 0 0;
		line-height: 1.4;
		word-break: break-word;
	}

	.form-status--ok {
		color: var(--color-success);
	}

	.form-status--error {
		color: var(--color-error);
	}

	@media (max-width: 840px) {
		.row {
			grid-template-columns: 1fr;
			gap: 0.35rem;
			align-items: start;
		}

		.row-control {
			justify-content: flex-start;
		}

		.row-control .input,
		.row-control .combobox,
		.row-control .password-wrap {
			width: 100%;
		}
	}
</style>
