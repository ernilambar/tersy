<script>
	import { saveSettings } from './lib/settings.js';

	let { settings, onSave, onClose } = $props();

	let apiUrl = $state(settings.apiUrl);
	let username = $state(settings.username);
	let password = $state(settings.password);
	let showPassword = $state(false);
	let error = $state('');

	async function handleSave() {
		if (!apiUrl.trim() || !username.trim() || !password.trim()) {
			error = 'All fields are required.';
			return;
		}
		const updated = {
			apiUrl: apiUrl.trim(),
			username: username.trim(),
			password: password.trim(),
		};
		await saveSettings(updated);
		onSave(updated);
	}

	function handleKeydown(e) {
		if (e.key === 'Escape') onClose();
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div
	class="overlay"
	onclick={(e) => e.target === e.currentTarget && onClose()}
	role="dialog"
	aria-modal="true"
	aria-labelledby="settings-title"
>
	<div class="modal">
		<div class="modal-header">
			<h2 id="settings-title" class="modal-title">Settings</h2>
			<button class="close-btn" onclick={onClose} aria-label="Close settings">✕</button>
		</div>

		<div class="modal-body">
			<div class="field">
				<label for="api-url">API URL</label>
				<input
					id="api-url"
					class="input"
					type="url"
					bind:value={apiUrl}
					placeholder="https://example.com/wp-json/notira/v1/generate"
					spellcheck="false"
				/>
				<p class="field-note">Full WordPress REST API endpoint URL.</p>
			</div>

			<div class="field">
				<label for="username">Username</label>
				<input
					id="username"
					class="input"
					type="text"
					bind:value={username}
					autocomplete="username"
					placeholder="WordPress username"
					spellcheck="false"
				/>
			</div>

			<div class="field">
				<label for="password">Application Password</label>
				<div class="password-wrap">
					<input
						id="password"
						class="input"
						type={showPassword ? 'text' : 'password'}
						bind:value={password}
						autocomplete="current-password"
						placeholder="xxxx xxxx xxxx xxxx xxxx xxxx"
					/>
					<button
						type="button"
						class="toggle-btn"
						onclick={() => (showPassword = !showPassword)}
					>
						{showPassword ? 'Hide' : 'Show'}
					</button>
				</div>
				<p class="field-note">WP Application Password — not your login password.</p>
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
