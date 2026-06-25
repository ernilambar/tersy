<script>
	import { onMount, onDestroy } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import Settings from './Settings.svelte';
	import { loadSettings } from './lib/settings.js';
	import { buildGenerationMetaLines, copyToClipboard, debounce } from './lib/utils.js';

	const MODES = [
		{ value: 'proofread', label: 'Proofread' },
		{ value: 'email', label: 'Email' },
	];

	const TONES = [
		{ value: 'professional', label: 'Professional' },
		{ value: 'match_original', label: 'Match original' },
		{ value: 'friendly', label: 'Friendly' },
		{ value: 'formal', label: 'Formal' },
		{ value: 'concise', label: 'Concise' },
		{ value: 'empathetic', label: 'Empathetic' },
		{ value: 'authoritative', label: 'Authoritative' },
		{ value: 'commanding', label: 'Commanding' },
		{ value: 'assertive', label: 'Assertive' },
		{ value: 'neutral', label: 'Neutral' },
	];

	const META_I18N = {
		metaProvider: 'Provider',
		metaModel: 'Model',
		metaTokens: 'Tokens',
		metaPrompt: 'Prompt',
		metaCompletion: 'Completion',
		metaTotal: 'Total',
		metaThought: 'Thought',
		metaFromCache: 'From cache',
	};

	const MIN_LENGTH = 20;
	const MAX_LENGTH = 5000;

	let settings = $state({ apiUrl: '', username: '', password: '' });
	let showSettings = $state(false);

	onMount(async () => {
		settings = await loadSettings();
	});

	let inputValue = $state('');
	let selectedMode = $state('proofread');
	let selectedTone = $state('match_original');
	let outputHtml = $state('');
	let generationMeta = $state(null);
	/** @type {'' | 'empty' | 'short' | 'long'} */
	let validationIssue = $state('');
	let noticeMessage = $state('');
	let noticeType = $state('success');
	/** @type {ReturnType<typeof setTimeout> | null} */
	let noticeTimeoutId = null;
	let generating = $state(false);
	let copyShowingCopied = $state(false);
	let charCountError = $state(false);

	/** @type {HTMLTextAreaElement | undefined} */
	let textareaEl = $state();
	/** @type {ReturnType<typeof setTimeout> | null} */
	let inputErrorTimeoutId = null;
	/** @type {ReturnType<typeof setTimeout> | null} */
	let copyTimeoutId = null;

	const isConfigured = $derived(
		Boolean(settings.apiUrl.trim() && settings.username.trim() && settings.password.trim())
	);
	const charCount = $derived(inputValue.length);
	const atLimit = $derived(charCount >= MAX_LENGTH);
	const exceedsMax = $derived(charCount > MAX_LENGTH);
	const inputHasValidationError = $derived(
		charCountError ||
			validationIssue === 'empty' ||
			validationIssue === 'short' ||
			validationIssue === 'long'
	);
	const validationMessage = $derived(
		validationIssue === 'empty'
			? 'Please enter some text.'
			: validationIssue === 'short'
				? `Minimum ${MIN_LENGTH} characters required.`
				: validationIssue === 'long'
					? `Text exceeds ${MAX_LENGTH} characters.`
					: ''
	);
	const metaLines = $derived(buildGenerationMetaLines(generationMeta, META_I18N));
	const hasOutput = $derived(outputHtml.trim().length > 0);
	const noticeVisible = $derived(noticeMessage.trim().length > 0);

	$effect(() => {
		const raw = inputValue.trim();
		if (raw) charCountError = false;
		if (!validationIssue) return;
		if (validationIssue === 'empty' && raw) {
			validationIssue = '';
			return;
		}
		if (
			validationIssue === 'short' &&
			raw.length >= MIN_LENGTH &&
			raw.length <= MAX_LENGTH
		) {
			validationIssue = '';
			return;
		}
		if (validationIssue === 'long' && raw.length <= MAX_LENGTH) {
			validationIssue = '';
		}
	});

	function setNotice(message = '', type = 'success') {
		if (noticeTimeoutId) clearTimeout(noticeTimeoutId);
		noticeMessage = message;
		noticeType = type === 'error' ? 'error' : 'success';
		if (message && type !== 'error') {
			noticeTimeoutId = setTimeout(() => {
				noticeMessage = '';
				noticeTimeoutId = null;
			}, 3000);
		}
	}

	function getOutputPlainText() {
		const tmp = document.createElement('div');
		tmp.innerHTML = outputHtml || '';
		return tmp.innerText || tmp.textContent || '';
	}

	function generate() {
		setNotice();
		const raw = inputValue.trim();
		const len = raw.length;

		if (!raw) {
			if (inputErrorTimeoutId) clearTimeout(inputErrorTimeoutId);
			validationIssue = 'empty';
			textareaEl?.focus();
			charCountError = true;
			inputErrorTimeoutId = setTimeout(() => {
				charCountError = false;
				inputErrorTimeoutId = null;
			}, 3000);
			return;
		}
		if (len < MIN_LENGTH) {
			validationIssue = 'short';
			textareaEl?.focus();
			return;
		}
		if (len > MAX_LENGTH) {
			validationIssue = 'long';
			textareaEl?.focus();
			return;
		}

		validationIssue = '';
		generating = true;
		generationMeta = null;

		const credentials = btoa(`${settings.username}:${settings.password}`);

		fetch(settings.apiUrl, {
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
				Authorization: `Basic ${credentials}`,
			},
			body: JSON.stringify({ input: raw, tone: selectedTone, mode: selectedMode }),
		})
			.then((res) => res.json().then((data) => ({ ok: res.ok, data })))
			.then((result) => {
				if (result.ok && result.data?.data?.output) {
					outputHtml = result.data.data.output;
					generationMeta = result.data.data.meta ?? null;
					setNotice('Generated successfully.');
				} else {
					generationMeta = null;
					const msg =
						result.data?.message || result.data?.code || 'Something went wrong.';
					setNotice(msg, 'error');
				}
			})
			.catch(() => {
				generationMeta = null;
				setNotice('Network error. Check your connection and API URL.', 'error');
			})
			.finally(() => {
				generating = false;
			});
	}

	function handleCopy() {
		if (!hasOutput) {
			setNotice('Nothing to copy.', 'error');
			return;
		}
		copyToClipboard({ text: getOutputPlainText(), html: outputHtml })
			.then(() => {
				if (copyTimeoutId) clearTimeout(copyTimeoutId);
				copyShowingCopied = true;
				copyTimeoutId = setTimeout(() => {
					copyShowingCopied = false;
					copyTimeoutId = null;
				}, 3000);
			})
			.catch((err) => {
				setNotice(
					err?.code === 'NOTHING_TO_COPY' ? 'Nothing to copy.' : 'Copy failed.',
					'error'
				);
			});
	}

	function handleSettingsSave(updated) {
		settings = updated;
		showSettings = false;
	}

	const debouncedGenerate = debounce(generate, 300);

	onDestroy(() => {
		if (inputErrorTimeoutId) clearTimeout(inputErrorTimeoutId);
		if (copyTimeoutId) clearTimeout(copyTimeoutId);
		if (noticeTimeoutId) clearTimeout(noticeTimeoutId);
	});
</script>

<div class="app">
	<header class="header">
		<h1 class="title">Nottify</h1>
		<button
			class="settings-btn"
			onclick={() => (showSettings = true)}
			title="Settings"
			aria-label="Open settings"
		>
			<svg
				xmlns="http://www.w3.org/2000/svg"
				width="15"
				height="15"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
				aria-hidden="true"
			>
				<circle cx="12" cy="12" r="3" />
				<path
					d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"
				/>
			</svg>
			Settings
		</button>
	</header>

	<main class="main">
		{#if !isConfigured}
			<div class="setup-notice">
				<p>Configure your API connection to get started.</p>
				<button class="btn btn-primary" onclick={() => (showSettings = true)}>
					Open Settings
				</button>
			</div>
		{:else}
			<div class="columns">
				<div class="column-left">
					<div class="panel">
						<div class="input-section">
							<label for="nf-input">Input Text</label>

							<div class="mode-section">
								<span class="mode-label" id="nf-mode-legend">Mode</span>
								<div class="mode-radios" role="group" aria-labelledby="nf-mode-legend">
									{#each MODES as item (item.value)}
										<label class="mode-option">
											<input
												type="radio"
												name="nf-mode"
												value={item.value}
												bind:group={selectedMode}
											/>
											<span>{item.label}</span>
										</label>
									{/each}
								</div>
							</div>

							<textarea
								id="nf-input"
								bind:this={textareaEl}
								class="textarea"
								class:textarea--error={inputHasValidationError || exceedsMax}
								rows="10"
								bind:value={inputValue}
								placeholder="Enter your text here..."
								aria-invalid={inputHasValidationError || exceedsMax}
								aria-describedby={validationMessage
									? 'nf-char-count nf-validation'
									: 'nf-char-count'}
							></textarea>

							<p
								id="nf-char-count"
								class="char-count"
								class:char-count--error={charCountError ||
									validationIssue === 'empty' ||
									validationIssue === 'short' ||
									validationIssue === 'long' ||
									exceedsMax}
								class:char-count--limit={atLimit}
							>
								{charCount}/{MAX_LENGTH} chars
								<span class="char-count-hint">(min {MIN_LENGTH})</span>
								{#if validationMessage}
									<span id="nf-validation" class="sr-only" role="alert">
										{validationMessage}
									</span>
								{/if}
							</p>
						</div>

						<div class="tone-section">
							<label for="nf-tone">Tone</label>
							<select id="nf-tone" bind:value={selectedTone}>
								{#each TONES as item (item.value)}
									<option value={item.value}>{item.label}</option>
								{/each}
							</select>
						</div>

						<div class="actions">
							<button
								type="button"
								class="btn btn-primary"
								disabled={generating}
								aria-busy={generating}
								onclick={debouncedGenerate}
							>
								Generate
							</button>
							<span
								class="spinner-host"
								class:spinner-host--active={generating}
								role="status"
								aria-live="polite"
								aria-label={generating ? 'Generating...' : undefined}
							>
								<svg
									class="spinner-svg"
									xmlns="http://www.w3.org/2000/svg"
									width="20"
									height="20"
									viewBox="0 0 24 24"
									fill="none"
									aria-hidden="true"
								>
									<circle
										class="spinner-track"
										cx="12"
										cy="12"
										r="10"
										stroke="currentColor"
										stroke-width="3"
										fill="none"
									/>
									<path
										d="M12 2a10 10 0 0 1 10 10"
										stroke="currentColor"
										stroke-width="3"
										stroke-linecap="round"
										fill="none"
									/>
								</svg>
							</span>
						</div>

						{#if metaLines.length > 0}
							<div class="meta" role="status" aria-live="polite">
								{#each metaLines as line, i (i)}
									<div class="meta-line">{line}</div>
								{/each}
							</div>
						{/if}
					</div>
				</div>

				<div class="column-right">
					<div class="panel panel--sticky">
						<div class="output-section">
							<div class="output-header">
								<span id="nf-output-title" class="output-title">Output</span>
								<button type="button" class="btn btn-secondary" onclick={handleCopy}>
									<span class="copy-label-wrap">
										{copyShowingCopied ? 'Copied!' : 'Copy'}
									</span>
								</button>
							</div>
							<div
								id="nf-output"
								class="output"
								class:output--filled={hasOutput}
								role="region"
								aria-labelledby="nf-output-title"
								aria-live="polite"
							>
								{#if hasOutput}
									<div class="output-html">{@html outputHtml}</div>
								{:else}
									<span class="output-placeholder" aria-hidden="true">
										Generated output will appear here...
									</span>
								{/if}
							</div>
						</div>
					</div>
				</div>
			</div>
		{/if}
	</main>

	{#if showSettings}
		<Settings {settings} onSave={handleSettingsSave} onClose={() => (showSettings = false)} />
	{/if}

	{#if noticeVisible}
		<div
			class="toast"
			class:toast--success={noticeType === 'success'}
			class:toast--error={noticeType === 'error'}
			role={noticeType === 'error' ? 'alert' : 'status'}
			aria-live={noticeType === 'error' ? 'assertive' : 'polite'}
			in:fly={{ duration: 220, x: 16, opacity: 0 }}
			out:fade={{ duration: 160 }}
		>
			<span class="toast-message">{noticeMessage}</span>
			{#if noticeType === 'error'}
				<button class="toast-dismiss" onclick={() => setNotice()} aria-label="Dismiss">×</button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.app {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
	}

	.header {
		background: var(--color-surface);
		border-bottom: 1px solid var(--color-border);
		padding: 0.75rem 1.5rem;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.title {
		margin: 0;
		font-size: 1.1rem;
		font-weight: 700;
	}

	.settings-btn {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		background: none;
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		padding: 0.35rem 0.7rem;
		font-size: 13px;
		font-family: inherit;
		color: var(--color-text-muted);
		cursor: pointer;
		transition: all 0.15s;
	}

	.settings-btn:hover {
		background: var(--color-bg);
		color: var(--color-text);
	}

	.main {
		padding: 1.5rem;
		flex: 1;
	}

	.setup-notice {
		background: #fff3cd;
		border: 1px solid #ffc107;
		border-radius: var(--radius);
		padding: 1rem 1.25rem;
		max-width: 480px;
		margin: 0 auto;
	}

	.setup-notice p {
		margin: 0 0 0.75rem;
	}

	.toast {
		position: fixed;
		top: 1.25rem;
		right: 1.25rem;
		z-index: 1000;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.625rem 0.875rem;
		border-radius: var(--radius);
		border: 1px solid transparent;
		font-size: 13px;
		max-width: 320px;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
	}

	.toast-message {
		flex: 1;
	}

	.toast-dismiss {
		flex-shrink: 0;
		background: none;
		border: none;
		cursor: pointer;
		font-size: 16px;
		line-height: 1;
		padding: 0 0 0 0.25rem;
		color: inherit;
		opacity: 0.6;
	}

	.toast-dismiss:hover {
		opacity: 1;
	}

	.toast--success {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: #1e4620;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1), inset 4px 0 0 var(--color-success);
	}

	.toast--error {
		background: var(--color-error-bg);
		border-color: var(--color-error-border);
		color: #2c3338;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1), inset 4px 0 0 var(--color-error);
	}

	.columns {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 1.5rem;
		align-items: start;
	}

	@media (max-width: 1024px) {
		.columns {
			grid-template-columns: 1fr;
		}
	}

	.panel {
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		padding: 1.5rem;
		box-shadow: var(--shadow);
	}

	.panel--sticky {
		position: sticky;
		top: 1.5rem;
	}

	@media (max-width: 782px) {
		.panel--sticky {
			position: static;
		}
	}

	.input-section label {
		display: block;
		font-weight: 600;
		margin-bottom: 0.5rem;
	}

	.mode-section {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1.25rem;
		margin: 0.75rem 0 1rem;
	}

	.mode-label {
		flex-shrink: 0;
		font-weight: 600;
	}

	.mode-radios {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1rem;
	}

	label.mode-option {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		cursor: pointer;
		font-weight: 400;
		margin: 0;
	}

	label.mode-option input[type='radio'] {
		width: 1rem;
		height: 1rem;
		margin: 0;
	}

	.textarea {
		width: 100%;
		padding: 0.5rem 0.625rem;
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		font-size: 13px;
		font-family: inherit;
		resize: vertical;
		color: var(--color-text);
	}

	.textarea:focus {
		outline: none;
		border-color: var(--color-primary);
		box-shadow: 0 0 0 1px var(--color-primary);
	}

	.textarea--error {
		border-color: var(--color-error);
		box-shadow: 0 0 0 1px var(--color-error);
	}

	.char-count {
		margin-top: 0.25rem;
		font-size: 12px;
		color: var(--color-text-muted);
	}

	.char-count--error {
		color: var(--color-error);
	}

	.char-count--limit {
		color: var(--color-error);
		font-weight: 600;
	}

	.char-count-hint {
		color: var(--color-text-muted);
	}

	.tone-section {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 1.25rem 0;
	}

	.tone-section label {
		font-weight: 600;
		white-space: nowrap;
	}

	.tone-section select {
		min-width: 10rem;
		padding: 0.35rem 0.5rem;
		border: 1px solid var(--color-border);
		border-radius: var(--radius);
		font-family: inherit;
		font-size: 13px;
		color: var(--color-text);
		background: var(--color-surface);
	}

	.actions {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-top: 1rem;
	}

	.spinner-host {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 20px;
		height: 20px;
		opacity: 0;
		transform: scale(0.92);
		transition:
			opacity 0.2s ease,
			transform 0.2s ease;
		pointer-events: none;
		color: var(--color-text-muted);
	}

	.spinner-host--active {
		opacity: 1;
		transform: scale(1);
	}

	.spinner-track {
		opacity: 0.2;
	}

	.spinner-host--active .spinner-svg {
		animation: spin 0.75s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	.meta {
		margin-top: 0.75rem;
		font-size: 12px;
		line-height: 1.5;
		color: var(--color-text-muted);
	}

	.meta-line + .meta-line {
		margin-top: 0.25rem;
	}

	.output-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-bottom: 0.5rem;
	}

	.output-title {
		display: block;
		font-weight: 600;
	}

	.output {
		border: 1px solid var(--color-border);
		background: #f6f7f7;
		border-radius: var(--radius);
		padding: 1rem;
		min-height: 6rem;
		max-height: 50vh;
		overflow: auto;
		white-space: pre-wrap;
		word-break: break-word;
		font-size: 13px;
	}

	.output--filled {
		white-space: normal;
	}

	.output-placeholder {
		color: #787c82;
		font-style: italic;
	}

	.output-html :global(*) {
		max-width: 100%;
	}

	.copy-label-wrap {
		display: inline-block;
		min-width: 5ch;
		text-align: center;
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
		line-height: 1.4;
	}

	.btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.btn-primary {
		background: var(--color-primary);
		color: #fff;
		border-color: var(--color-primary);
	}

	.btn-primary:hover:not(:disabled) {
		background: var(--color-primary-hover);
		border-color: var(--color-primary-hover);
	}

	.btn-secondary {
		background: var(--color-surface);
		color: var(--color-text);
		border-color: var(--color-border);
	}

	.btn-secondary:hover:not(:disabled) {
		background: var(--color-bg);
	}

	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		border: 0;
	}
</style>
