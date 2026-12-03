<script>
	import { onMount, onDestroy } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { Events } from '@wailsio/runtime';
	import { VerdyService } from '../bindings/github.com/ernilambar/verdy/index.js';
	import Settings from './Settings.svelte';
	import { loadSettings } from './lib/settings.js';
	import { buildGenerationMetaLines, copyToClipboard, debounce } from './lib/utils.js';
	import { sanitizeHtml } from './lib/sanitize.js';
	import { MAX_LENGTH, MIN_LENGTH, inputLengthIssue } from './lib/limits.js';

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

	// Mirrors the backend budget in api.go: the HTTP request gives up after 3
	// minutes, so this watchdog only fires when the binding call never settles.
	const GENERATE_WATCHDOG_MS = 195000;

	let settings = $state({ endpoint: '', apiKey: '', model: '', theme: 'system', hasApiKey: false });
	/** @type {'editor' | 'settings'} */
	let page = $state('editor');
	// Gates the setup banner so it does not flash before settings load.
	let settingsLoaded = $state(false);

	onMount(async () => {
		settings = await loadSettings();
		settingsLoaded = true;
	});

	// Native menu items emit these events; keep the frontend as the only owner
	// of UI state. onMount's cleanup detaches them when the app unmounts.
	onMount(() => {
		const offSettings = Events.On('app:settings', openSettings);
		const offNew = Events.On('app:new', resetTask);
		const offOpen = Events.On('app:open-file', (event) => handleOpenFile(event.data));
		const offSaveOutput = Events.On('app:save-output', handleSaveOutput);
		return () => {
			offSettings();
			offNew();
			offOpen();
			offSaveOutput();
		};
	});

	let inputValue = $state('');
	let selectedMode = $state('proofread');
	let selectedTone = $state('match_original');
	let outputContent = $state('');
	/** @type {'html' | 'text'} */
	let outputKind = $state('text');
	let editingOutput = $state(false);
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
	/** @type {ReturnType<typeof setTimeout> | null} */
	let generateWatchdogId = null;
	// In-flight Generate call, kept so the UI can cancel it.
	/** @type {{ cancel?: (cause?: any) => any } | null} */
	let inFlight = null;
	// Bumped whenever a request is cancelled or superseded, so a late response is
	// discarded instead of repainting the panes.
	let generateToken = 0;

	/** @type {HTMLDivElement | undefined} */
	let outputEl = $state();
	/** @type {HTMLTextAreaElement | undefined} */
	let outputTextareaEl = $state();

	const isConfigured = $derived(Boolean(settings.endpoint.trim() && settings.model.trim()));

	// Explicit light/dark overrides the system preference via app.css; leaving
	// the attribute unset keeps the stylesheet's prefers-color-scheme rules.
	$effect(() => {
		const root = document.documentElement;
		if (settings.theme === 'light' || settings.theme === 'dark') {
			root.dataset.theme = settings.theme;
		} else {
			delete root.dataset.theme;
		}
	});
	const charCount = $derived(inputValue.length);
	const nearLimit = $derived(charCount >= MAX_LENGTH * 0.9);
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
	const hasOutput = $derived(outputContent.trim().length > 0);
	const resetDisabled = $derived(!inputValue.trim() && !hasOutput && generationMeta === null);
	const noticeVisible = $derived(noticeMessage.trim().length > 0);

	// Rendered model output must stay inert: following a link would replace the
	// app's WebView with a page the endpoint chose, and the Wails runtime
	// exposes the service bindings to whatever document is loaded there.
	$effect(() => {
		const el = outputEl;
		if (!el) return;
		const blockNavigation = (event) => {
			if (event.target.closest?.('a[href]')) event.preventDefault();
		};
		el.addEventListener('click', blockNavigation);
		return () => el.removeEventListener('click', blockNavigation);
	});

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

	function getEditableHtmlEl() {
		return outputEl?.querySelector('.output-html') ?? null;
	}

	function getOutputPlainText() {
		if (outputKind !== 'html') return outputContent;
		if (editingOutput) return getEditableHtmlEl()?.innerText || '';
		const tmp = document.createElement('div');
		tmp.innerHTML = outputContent || '';
		return tmp.innerText || tmp.textContent || '';
	}

	function insertAtCaret(node) {
		const selection = window.getSelection();
		if (!selection || selection.rangeCount === 0) return;
		const range = selection.getRangeAt(0);
		range.deleteContents();
		range.insertNode(node);
		const after = document.createRange();
		after.setStartAfter(node);
		after.collapse(true);
		selection.removeAllRanges();
		selection.addRange(after);
	}

	function insertSanitizedHtml(html) {
		const selection = window.getSelection();
		if (!selection || selection.rangeCount === 0) return;
		const template = document.createElement('template');
		template.innerHTML = html;
		const fragment = template.content;
		const last = fragment.lastChild;
		if (!last) return;
		const range = selection.getRangeAt(0);
		range.deleteContents();
		range.insertNode(fragment);
		const after = document.createRange();
		after.setStartAfter(last);
		after.collapse(true);
		selection.removeAllRanges();
		selection.addRange(after);
	}

	// The rendered output is the only editable surface for rich output, so the
	// sanitizer has to run again on anything pasted or dropped into it.
	function handleOutputPaste(event) {
		if (!editingOutput || outputKind !== 'html') return;
		const clipboard = event.clipboardData;
		const html = clipboard?.getData('text/html');
		if (!html) return;
		event.preventDefault();
		const safe = sanitizeHtml(html);
		if (safe.trim()) {
			insertSanitizedHtml(safe);
		} else {
			insertAtCaret(document.createTextNode(clipboard?.getData('text/plain') || ''));
		}
	}

	function handleOutputDrop(event) {
		if (editingOutput && outputKind === 'html') event.preventDefault();
	}

	function handleOutputKeydown(event) {
		if (!editingOutput || event.key !== 'Escape') return;
		event.preventDefault();
		if (outputKind === 'html') {
			const el = getEditableHtmlEl();
			if (el) outputContent = sanitizeHtml(el.innerHTML);
		}
		editingOutput = false;
	}

	function toggleOutputEdit() {
		if (!hasOutput) return;
		if (editingOutput) {
			if (outputKind === 'html') {
				const el = getEditableHtmlEl();
				if (el) outputContent = sanitizeHtml(el.innerHTML);
			}
			editingOutput = false;
			return;
		}
		editingOutput = true;
		requestAnimationFrame(() => {
			if (outputKind === 'text') {
				outputTextareaEl?.focus();
			} else {
				getEditableHtmlEl()?.focus();
			}
		});
	}

	function openSettings() {
		page = 'settings';
	}

	function closeSettings() {
		page = 'editor';
	}

	function generate() {
		if (generating) return;
		if (!isConfigured) {
			openSettings();
			return;
		}
		setNotice();
		const raw = inputValue.trim();
		const issue = inputLengthIssue(raw);

		if (issue === 'empty') {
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
		if (issue === 'short' || issue === 'long') {
			validationIssue = issue;
			textareaEl?.focus();
			return;
		}

		validationIssue = '';
		editingOutput = false;
		generating = true;
		generationMeta = null;

		const token = ++generateToken;
		const request = VerdyService.Generate({
			input: raw,
			tone: selectedTone,
			mode: selectedMode,
		});
		inFlight = request;

		// Last-resort release. Go owns the request deadline, but a binding call
		// that never settles must not leave the app stuck in the busy state.
		if (generateWatchdogId) clearTimeout(generateWatchdogId);
		generateWatchdogId = setTimeout(() => {
			if (token !== generateToken) return;
			cancelGenerate('The request did not finish in time. Try again.', 'error');
		}, GENERATE_WATCHDOG_MS);

		request
			.then((result) => {
				if (token !== generateToken) return;
				if (result.ok && result.output) {
					// The endpoint is untrusted: strip anything executable or
					// remotely loading before rendering or copying the output.
					const output = sanitizeHtml(result.output);
					if (!output.trim()) {
						generationMeta = null;
						setNotice('The response contained no displayable text.', 'error');
						return;
					}
					outputContent = output;
					outputKind = /<[a-z][^>]*>/i.test(output) ? 'html' : 'text';
					generationMeta = result.meta ?? null;
					setNotice('Generated successfully.');
				} else {
					generationMeta = null;
					setNotice(result.message || 'Something went wrong.', 'error');
				}
			})
			.catch((err) => {
				if (token !== generateToken) return;
				generationMeta = null;
				setNotice(requestErrorMessage(err), 'error');
			})
			.finally(() => {
				if (token !== generateToken) return;
				inFlight = null;
				stopGenerateWatchdog();
				generating = false;
			});
	}

	function stopGenerateWatchdog() {
		if (generateWatchdogId) {
			clearTimeout(generateWatchdogId);
			generateWatchdogId = null;
		}
	}

	// Ends the in-flight call from this side. The token is bumped first so a
	// response that is already on its way is discarded rather than rendered.
	function cancelGenerate(message = 'Generation cancelled.', type = 'success') {
		if (!generating) return;
		generateToken += 1;
		generating = false;
		stopGenerateWatchdog();
		const pending = inFlight;
		inFlight = null;
		if (pending && typeof pending.cancel === 'function') {
			// Rejects the request with a CancelError, which its own handlers ignore
			// because the token no longer matches.
			Promise.resolve(pending.cancel('cancelled')).catch(() => {});
		}
		setNotice(message, type);
	}

	// The backend already phrases the failures a user can act on; raw transport
	// errors ("dial tcp ...") are noise and get the generic message instead.
	function requestErrorMessage(err) {
		const message = typeof err?.message === 'string' ? err.message.trim() : '';
		if (message.startsWith('Request timed out') || message === 'The provider response was too large.') {
			return message;
		}
		return 'Network error. Check your connection and endpoint URL.';
	}

	function handleCopy() {
		const html =
			outputKind === 'html'
				? sanitizeHtml(
						editingOutput ? getEditableHtmlEl()?.innerHTML : outputContent
					)
				: null;
		const text = getOutputPlainText();
		if (!text.trim()) {
			setNotice('Nothing to copy.', 'error');
			return;
		}
		copyToClipboard({ text, html: html?.trim() ? html : null })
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

	function handleGlobalKeydown(event) {
		if (event.isComposing) return;
		if (page !== 'editor') return;
		// A running request always has an escape hatch, so a slow provider cannot
		// trap the user in the generating state. Cancelling the queued debounce as
		// well covers the window before the request starts.
		if (event.key === 'Escape') {
			debouncedGenerate.cancel();
			if (generating) {
				event.preventDefault();
				cancelGenerate();
			}
			return;
		}
		if (!event.metaKey || event.ctrlKey || event.altKey) return;
		if (event.key === 'Enter' && !event.shiftKey) {
			event.preventDefault();
			if (!generating) generate();
			return;
		}
		if (event.key === '.' && generating && !event.shiftKey) {
			event.preventDefault();
			cancelGenerate();
			return;
		}
		if (event.shiftKey && event.key.toLowerCase() === 'c') {
			event.preventDefault();
			handleCopy();
		}
	}

	// Clears the current task but keeps mode/tone, which are sticky
	// preferences.
	function clearTaskState() {
		debouncedGenerate.cancel();
		if (inputErrorTimeoutId) {
			clearTimeout(inputErrorTimeoutId);
			inputErrorTimeoutId = null;
		}
		if (copyTimeoutId) {
			clearTimeout(copyTimeoutId);
			copyTimeoutId = null;
		}
		inputValue = '';
		outputContent = '';
		outputKind = 'text';
		editingOutput = false;
		generationMeta = null;
		validationIssue = '';
		charCountError = false;
		copyShowingCopied = false;
		setNotice();
	}

	// Guarded because a queued or in-flight generation would otherwise
	// repopulate the panes after the reset.
	function resetTask() {
		if (generating) return;
		clearTaskState();
		if (page === 'editor') textareaEl?.focus();
	}

	// The backend validates and loads the file; this only owns the UI state.
	// A cancelled dialog emits nothing, so the current task stays untouched.
	function handleOpenFile(result) {
		if (!result?.ok) {
			if (result?.message) setNotice(result.message, 'error');
			return;
		}
		if (generating) {
			setNotice('Wait for the current generation to finish.', 'error');
			return;
		}
		const content = result.content ?? '';
		if (content.length > MAX_LENGTH) {
			setNotice(`File is too large. Maximum ${MAX_LENGTH} characters.`, 'error');
			return;
		}
		clearTaskState();
		inputValue = content;
		page = 'editor';
		requestAnimationFrame(() => {
			textareaEl?.focus();
			if (textareaEl) textareaEl.scrollTop = 0;
		});
	}

	// The backend owns the save panel and the file write; the frontend only
	// supplies the output text as plain text, including edits in progress.
	async function handleSaveOutput() {
		const text = getOutputPlainText();
		if (!text.trim()) {
			setNotice('Nothing to save.', 'error');
			return;
		}
		try {
			const path = await VerdyService.SaveOutput(text);
			if (path) setNotice('Output saved.');
		} catch (err) {
			const message = typeof err?.message === 'string' ? err.message.trim() : '';
			setNotice(message || 'Could not save the file.', 'error');
		}
	}

	async function handleSettingsSave() {
		settings = await loadSettings();
		closeSettings();
	}

	const debouncedGenerate = debounce(generate, 300);

	onDestroy(() => {
		if (inputErrorTimeoutId) clearTimeout(inputErrorTimeoutId);
		if (copyTimeoutId) clearTimeout(copyTimeoutId);
		if (noticeTimeoutId) clearTimeout(noticeTimeoutId);
		stopGenerateWatchdog();
		const pending = inFlight;
		inFlight = null;
		if (pending && typeof pending.cancel === 'function') {
			Promise.resolve(pending.cancel('cancelled')).catch(() => {});
		}
	});
</script>

<svelte:window onkeydown={handleGlobalKeydown} />

<div class="app">
	{#if page === 'settings'}
		<Settings {settings} onSave={handleSettingsSave} onClose={closeSettings} />
	{:else}
		{#if settingsLoaded && !isConfigured}
			<div class="setup-banner" role="status">
				<p class="setup-banner-text">
					<strong>Connect an AI service to start.</strong>
					Add your provider details in Settings.
				</p>
				<button type="button" class="btn btn-primary" onclick={openSettings}>Set Up</button>
			</div>
		{/if}
		<header class="toolbar">
			<div class="segmented" role="radiogroup" aria-label="Mode">
				{#each MODES as item (item.value)}
					<label class="segment">
						<input
							class="sr-only"
							type="radio"
							name="nf-mode"
							value={item.value}
							bind:group={selectedMode}
						/>
						<span>{item.label}</span>
					</label>
				{/each}
			</div>

			<label class="tone">
				<span class="tone-label">Tone</span>
				<select class="select" bind:value={selectedTone}>
					{#each TONES as item (item.value)}
						<option value={item.value}>{item.label}</option>
					{/each}
				</select>
			</label>

			<div class="toolbar-spacer"></div>

			<button
				type="button"
				class="btn btn-ghost icon-btn"
				aria-label="New task"
				title="New task (⌘N)"
				disabled={resetDisabled || generating}
				onclick={resetTask}
			>
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
					<path d="M14 2v6h6" />
					<path d="M12 18v-6" />
					<path d="M9 15h6" />
				</svg>
			</button>

			<button
				type="button"
				class="btn btn-ghost icon-btn"
				aria-label="Settings"
				title="Settings (⌘,)"
				onclick={openSettings}
			>
				<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
					<circle cx="12" cy="12" r="3" />
				</svg>
			</button>

			{#if generating}
				<button
					type="button"
					class="btn btn-secondary generate"
					aria-label="Cancel generation"
					title="Cancel (Esc)"
					onclick={() => cancelGenerate()}
				>
					<span class="spinner" aria-hidden="true"></span>
					Cancel
					<kbd class="kbd" aria-hidden="true">Esc</kbd>
				</button>
			{:else}
				<button
					type="button"
					class="btn btn-primary generate"
					onclick={debouncedGenerate}
				>
					Generate
					<kbd class="kbd" aria-hidden="true">⌘↵</kbd>
				</button>
			{/if}
		</header>

		<main class="workspace">
			<section class="pane">
				<textarea
					id="nf-input"
					aria-label="Input"
					bind:this={textareaEl}
					class="editor"
					class:editor--error={inputHasValidationError || exceedsMax}
					bind:value={inputValue}
					spellcheck="false"
					autocorrect="off"
					autocapitalize="off"
					placeholder="Paste or type text…"
					aria-invalid={inputHasValidationError || exceedsMax}
					aria-describedby={validationMessage ? 'nf-char-count nf-validation' : 'nf-char-count'}
				></textarea>
			</section>

			<section class="pane pane--output" aria-label="Output">
				<div class="pane-actions">
					{#if hasOutput}
						<button
							type="button"
							class="btn btn-ghost edit-output"
							aria-pressed={editingOutput}
							onclick={toggleOutputEdit}
						>
							{editingOutput ? 'Done' : 'Edit'}
						</button>
					{/if}
					<button
						type="button"
						class="btn btn-ghost copy"
						title="Copy output (⇧⌘C)"
						disabled={!hasOutput && !editingOutput}
						onclick={handleCopy}
					>
						{#if copyShowingCopied}
							<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5" /></svg>
							Copied
						{:else}
							<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="12" height="12" rx="2" /><path d="M5 15V5a2 2 0 0 1 2-2h10" /></svg>
							Copy
						{/if}
					</button>
				</div>
				{#if editingOutput && outputKind === 'text'}
					<textarea
						bind:this={outputTextareaEl}
						class="editor"
						bind:value={outputContent}
						spellcheck="false"
						autocorrect="off"
						autocapitalize="off"
						aria-label="Edit output"
						onkeydown={handleOutputKeydown}
					></textarea>
				{:else}
					<div
						id="nf-output"
						bind:this={outputEl}
						class="output selectable"
						class:output--busy={generating}
						aria-live={editingOutput ? 'off' : 'polite'}
					>
						{#if hasOutput}
							{#if outputKind === 'html'}
								<div
									class="output-html"
									contenteditable={editingOutput ? 'true' : 'false'}
									role={editingOutput ? 'textbox' : null}
									aria-multiline={editingOutput ? 'true' : null}
									aria-label={editingOutput ? 'Edit output' : null}
									onpaste={handleOutputPaste}
									ondrop={handleOutputDrop}
									onkeydown={handleOutputKeydown}
								>{@html outputContent}</div>
							{:else}
								<div class="output-text">{outputContent}</div>
							{/if}
						{:else}
							<span class="output-placeholder" aria-hidden="true">
								{generating ? 'Working on it…' : 'Result appears here.'}
							</span>
						{/if}
					</div>
				{/if}
			</section>
		</main>

		<footer class="statusbar">
			<p
				id="nf-char-count"
				class="char-count"
				class:char-count--error={charCountError ||
					validationIssue === 'empty' ||
					validationIssue === 'short' ||
					validationIssue === 'long' ||
					exceedsMax}
				class:char-count--limit={nearLimit}
			>
				{#if validationMessage}
					<span id="nf-validation" role="alert">{validationMessage}</span>
					<span class="dot" aria-hidden="true">·</span>
				{/if}
				{#if nearLimit}
					{charCount.toLocaleString()} / {MAX_LENGTH.toLocaleString()}
				{:else}
					{charCount.toLocaleString()} {charCount === 1 ? 'character' : 'characters'}
				{/if}
			</p>
			{#if metaLines.length > 0}
				<button
					type="button"
					class="meta-toggle"
					popovertarget="nf-meta"
					aria-label="Generation details"
					title="Generation details"
				>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10" /><path d="M12 16v-4" /><path d="M12 8h.01" /></svg>
				</button>
				<div id="nf-meta" class="meta-popover" popover>
					{#each metaLines as line}
						<p>{line}</p>
					{/each}
				</div>
			{/if}
		</footer>
	{/if}

	{#if noticeVisible}
		<div
			class="toast"
			class:toast--success={noticeType === 'success'}
			class:toast--error={noticeType === 'error'}
			role={noticeType === 'error' ? 'alert' : 'status'}
			aria-live={noticeType === 'error' ? 'assertive' : 'polite'}
			in:fly={{ duration: 220, y: 8, opacity: 0 }}
			out:fade={{ duration: 160 }}
		>
			<span class="toast-dot" aria-hidden="true"></span>
			<span class="toast-message">{noticeMessage}</span>
			{#if noticeType === 'error'}
				<button class="toast-dismiss" onclick={() => setNotice()} aria-label="Dismiss">×</button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.app {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}

	/* Empty state */

	.setup-banner {
		display: flex;
		align-items: center;
		flex-shrink: 0;
		gap: 0.75rem;
		padding: 0.5rem 1rem 0.5rem 1.25rem;
		background: var(--color-bg-subtle);
		border-bottom: 1px solid var(--color-hairline);
	}

	.setup-banner-text {
		flex: 1;
		margin: 0;
		color: var(--color-text-muted);
	}

	.setup-banner-text strong {
		color: var(--color-text);
		font-weight: 600;
	}

	/* Toolbar */

	.toolbar {
		display: flex;
		align-items: center;
		flex-shrink: 0;
		gap: 0.75rem;
		height: 44px;
		padding: 0 1rem 0 1.25rem;
		border-bottom: 1px solid var(--color-hairline);
	}

	.toolbar-spacer {
		flex: 1;
	}

	.tone {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
	}

	.tone-label {
		color: var(--color-text-muted);
	}

	.generate {
		min-width: 7.5rem;
	}

	.icon-btn {
		flex-shrink: 0;
		width: 28px;
		padding: 0;
	}

	.icon-btn:hover:not(:disabled) {
		color: var(--color-text);
	}

	.kbd {
		font-family: inherit;
		font-size: 11px;
		opacity: 0.7;
	}

	/* Workspace */

	.workspace {
		flex: 1;
		min-height: 0;
		display: grid;
		grid-template-columns: 1fr 1fr;
	}

	.pane {
		display: flex;
		flex-direction: column;
		min-width: 0;
		min-height: 0;
	}

	.pane--output {
		position: relative;
		border-left: 1px solid var(--color-hairline);
	}

	.pane-actions {
		position: absolute;
		top: 0.5rem;
		right: 0.75rem;
		z-index: 1;
		background: var(--color-bg);
		border-radius: var(--radius-sm);
		display: flex;
		align-items: center;
		gap: 0.25rem;
	}

	.editor,
	.output {
		flex: 1;
		min-height: 0;
		padding: 2.25rem 1.25rem 1.25rem;
		font-size: 15px;
		line-height: 1.65;
		overflow: auto;
	}

	.editor {
		width: 100%;
		border: none;
		background: transparent;
		color: var(--color-text);
		font-family: inherit;
		resize: none;
		transition: box-shadow 0.15s var(--ease);
	}

	.editor::placeholder {
		color: var(--color-text-faint);
	}

	.editor:focus {
		outline: none;
	}

	.editor--error {
		box-shadow: inset 0 0 0 2px var(--color-error-soft);
	}

	.output {
		white-space: pre-wrap;
		word-break: break-word;
		transition: opacity 0.2s var(--ease);
	}

	.output--busy {
		opacity: 0.5;
	}

	.output-text {
		white-space: pre-wrap;
		word-break: break-word;
	}

	.output-html {
		white-space: normal;
	}

	.output-html[contenteditable='true'] {
		cursor: text;
		outline: none;
	}

	.output-html[contenteditable='true']:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 2px;
		border-radius: var(--radius-sm);
	}

	.output-html :global(p) {
		margin: 0 0 0.85em;
	}

	.output-html :global(*) {
		max-width: 100%;
	}

	.output-placeholder {
		color: var(--color-text-faint);
	}

	.copy,
	.edit-output {
		height: 26px;
		padding: 0 0.6rem;
		font-size: 12px;
	}

	/* Status bar */

	.statusbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		height: 28px;
		padding: 0 1.25rem;
		border-top: 1px solid var(--color-hairline);
		font-size: 11px;
		color: var(--color-text-muted);
		font-variant-numeric: tabular-nums;
	}

	.statusbar p {
		margin: 0;
		white-space: nowrap;
	}

	.char-count--error {
		color: var(--color-error);
	}

	.char-count--limit {
		font-weight: 600;
	}

	.dot {
		margin: 0 0.35rem;
	}

	.meta-toggle {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 22px;
		height: 22px;
		padding: 0;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: var(--color-text-muted);
		cursor: pointer;
	}

	.meta-toggle:hover {
		background: var(--color-control-hover);
		color: var(--color-text);
	}

	.meta-toggle:focus-visible {
		outline: 2px solid var(--color-focus);
		outline-offset: 1px;
	}

	.meta-popover {
		position: fixed;
		inset: auto 1.25rem 34px auto;
		margin: 0;
		max-width: min(360px, calc(100% - 2.5rem));
		padding: 0.6rem 0.75rem;
		border: 1px solid var(--color-hairline);
		border-radius: 10px;
		background: var(--color-bg-elevated);
		box-shadow: var(--shadow-float);
		color: var(--color-text);
		font-size: 12px;
		font-variant-numeric: tabular-nums;
	}

	.meta-popover p {
		margin: 0;
		white-space: normal;
		overflow-wrap: anywhere;
	}

	.meta-popover p + p {
		margin-top: 0.3rem;
	}

	/* Toast */

	.toast {
		position: fixed;
		bottom: 2.75rem;
		left: 50%;
		translate: -50% 0;
		z-index: 1000;
		display: flex;
		align-items: center;
		gap: 0.55rem;
		max-width: min(420px, calc(100% - 2rem));
		padding: 0.5rem 0.75rem 0.5rem 0.875rem;
		border-radius: 999px;
		background: var(--color-bg-elevated);
		box-shadow: var(--shadow-float);
		font-size: 13px;
	}

	.toast-dot {
		flex-shrink: 0;
		width: 7px;
		height: 7px;
		border-radius: 50%;
	}

	.toast--success .toast-dot {
		background: var(--color-success);
	}

	.toast--error .toast-dot {
		background: var(--color-error);
	}

	.toast-message {
		flex: 1;
	}

	.toast-dismiss {
		flex-shrink: 0;
		display: grid;
		place-items: center;
		width: 20px;
		height: 20px;
		padding: 0;
		border: none;
		border-radius: 50%;
		background: var(--color-control);
		color: var(--color-text-muted);
		font-size: 14px;
		line-height: 1;
		cursor: pointer;
	}

	.toast-dismiss:hover {
		background: var(--color-control-hover);
		color: var(--color-text);
	}
</style>
