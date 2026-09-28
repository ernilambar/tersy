use std::fs;
use std::path::PathBuf;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager};

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
struct Settings {
	#[serde(default)]
	endpoint: String,
	#[serde(rename = "apiKey", default)]
	api_key: String,
	#[serde(default)]
	model: String,
}

#[derive(Debug, Serialize)]
struct SettingsView {
	endpoint: String,
	#[serde(rename = "apiKey")]
	api_key: String,
	model: String,
	#[serde(rename = "hasApiKey")]
	has_api_key: bool,
}

#[derive(Debug, Deserialize)]
struct GenerateRequest {
	input: String,
	tone: String,
	mode: String,
}

#[derive(Debug, Serialize)]
struct GenerateResult {
	ok: bool,
	#[serde(skip_serializing_if = "Option::is_none")]
	output: Option<String>,
	#[serde(skip_serializing_if = "Option::is_none")]
	meta: Option<serde_json::Value>,
	#[serde(skip_serializing_if = "Option::is_none")]
	message: Option<String>,
}

const PROOFREAD_SYSTEM: &str = "You are an expert proofreader. Apply minimal edits: correct grammar, spelling, and punctuation; improve clarity only when necessary. Preserve the author's meaning, point of view, and general structure. Do not recast the text into another genre or rewrite for flow unless a phrase is genuinely unclear. Replace any vulgar, offensive, or slang words with professional, polite, or neutral equivalents. Preserve the intended meaning. Do not repeat or echo inappropriate language in your output. Preserve the full input: if the text includes a salutation, sign-off, or other framing, keep it. Do not strip greetings or closings. Preserve the input's format exactly: if the input contains HTML tags, output clean HTML; if it is Markdown (headings, bullet lists, numbered lists, bold, italic, etc.), output Markdown preserving all structural elements; if it is plain text, output plain text. Never introduce HTML tags that are not already present in the original input.";

const PROOFREAD_USER: &str = "Proofread the following text with minimal changes. Correct errors and improve clarity only where needed; preserve structure, meaning, and the author's voice and point of view (including first- and second-person usage as written).\n\nReturn only the corrected text. Preserve the original format: if the input is plain text, return plain text; if it contains HTML, return clean HTML; if it is Markdown, return Markdown with all headings, bullets, and structure intact. Do not wrap the output in code fences.";

const EMAIL_SYSTEM_PREFIX: &str = "You are an expert email writer. Transform the given notes, bullet points, or rough draft into a polished, well-written email.";

const EMAIL_SYSTEM_BODY: &str = "Match the register appropriate to the input's context and audience — whether a colleague, client, vendor, or external party. No slang, no casual phrasing, no emojis, no exclamation marks unless the input explicitly requires them. Structure requirements (mandatory): The email MUST open with exactly \"Hi,\" on its own line, followed by a blank line. The email MUST close with exactly \"Regards,\" on its own line at the end. Do not include a name after \"Regards,\". Do not add subject lines, headers, or signatures beyond the closing. Body: match the length and detail of the input — do not pad, add filler sentences, or introduce context/pleasantries not implied by the input. A one-sentence input should produce a one-to-two-sentence body, not multiple paragraphs. Preserve the intent and all factual details from the input. Improve clarity, grammar, and flow. Do not invent facts, names, dates, or commitments not present in the input. Output only the email text. No preamble, no explanation, no code fences.";

const EMAIL_USER: &str = "Write a formal email based on the following notes or draft. Open with \"Hi,\" and close with \"Regards,\". Output only the email.";

const EMAIL_DEFAULT_TONE: &str = "formal and professional, but not stiff or bureaucratic";

fn tone_instruction(tone: &str) -> Option<&'static str> {
	match tone {
		"professional" => Some(
			"professional and business-appropriate — polished, clear, and suitable for workplace communication",
		),
		"formal" => Some(
			"formal — structured, precise, and respectful with complete sentences and proper conventions",
		),
		"friendly" => Some("friendly and approachable — warm, conversational, and personable"),
		"neutral" => Some("neutral and objective — even, unbiased, and matter-of-fact"),
		"empathetic" => Some(
			"empathetic and supportive — understanding, compassionate, and considerate of the reader's perspective",
		),
		"assertive" => Some(
			"assertive and confident — direct, clear, and self-assured without being aggressive",
		),
		"concise" => Some(
			"concise — brief and to the point, using the fewest words needed without losing meaning",
		),
		"authoritative" => Some("authoritative — knowledgeable, credible, and decisive"),
		"commanding" => Some("commanding — direct and imperative, conveying clear direction"),
		_ => None,
	}
}

fn build_prompt(mode: &str, tone: &str) -> (String, String) {
	if mode == "email" {
		let tone_line = match tone_instruction(tone) {
			Some(instruction) => format!("Tone: {instruction}."),
			None => format!("Tone: {EMAIL_DEFAULT_TONE}."),
		};
		let system = format!("{EMAIL_SYSTEM_PREFIX} {tone_line} {EMAIL_SYSTEM_BODY}");
		(system, EMAIL_USER.to_string())
	} else {
		let tone_line = match tone_instruction(tone) {
			Some(instruction) => {
				format!("Style target: {tone} — rewrite in a {instruction} tone while preserving meaning.")
			}
			None => "Tone: must match the original tone.".to_string(),
		};
		let system = format!("{PROOFREAD_SYSTEM} {tone_line}");
		(system, PROOFREAD_USER.to_string())
	}
}

fn chat_completions_url(endpoint: &str) -> String {
	let trimmed = endpoint.trim().trim_end_matches('/');
	if trimmed.ends_with("/chat/completions") {
		trimmed.to_string()
	} else {
		format!("{trimmed}/chat/completions")
	}
}

fn endpoint_host(endpoint: &str) -> Option<String> {
	let trimmed = endpoint.trim();
	if trimmed.is_empty() {
		return None;
	}
	let without_scheme = trimmed.split("://").nth(1).unwrap_or(trimmed);
	let host = without_scheme.split('/').next().unwrap_or("").trim();
	if host.is_empty() {
		None
	} else {
		Some(host.to_string())
	}
}

fn build_meta(body: &serde_json::Value, settings: &Settings) -> serde_json::Value {
	let mut meta = serde_json::Map::new();

	let model = body
		.get("model")
		.and_then(|value| value.as_str())
		.unwrap_or_else(|| settings.model.trim());
	meta.insert("model".to_string(), serde_json::json!({ "id": model }));

	if let Some(host) = endpoint_host(&settings.endpoint) {
		meta.insert("provider".to_string(), serde_json::json!({ "name": host }));
	}

	if let Some(usage) = body.get("usage") {
		let mut tokens = serde_json::Map::new();
		if let Some(value) = usage.get("prompt_tokens").and_then(|value| value.as_u64()) {
			tokens.insert("promptTokens".to_string(), serde_json::json!(value));
		}
		if let Some(value) = usage.get("completion_tokens").and_then(|value| value.as_u64()) {
			tokens.insert("completionTokens".to_string(), serde_json::json!(value));
		}
		if let Some(value) = usage.get("total_tokens").and_then(|value| value.as_u64()) {
			tokens.insert("totalTokens".to_string(), serde_json::json!(value));
		}
		if !tokens.is_empty() {
			meta.insert("token_usage".to_string(), serde_json::Value::Object(tokens));
		}
	}

	serde_json::Value::Object(meta)
}

#[cfg(unix)]
fn set_permissions(path: &std::path::Path, mode: u32) -> std::io::Result<()> {
	use std::os::unix::fs::PermissionsExt;
	fs::set_permissions(path, fs::Permissions::from_mode(mode))
}

fn settings_path(app: &AppHandle) -> Result<PathBuf, String> {
	let dir = app
		.path()
		.app_config_dir()
		.map_err(|e| format!("Could not resolve config directory: {e}"))?;
	Ok(dir.join("settings.json"))
}

fn read_settings(app: &AppHandle) -> Settings {
	let Ok(path) = settings_path(app) else {
		return Settings::default();
	};
	fs::read_to_string(path)
		.ok()
		.and_then(|raw| serde_json::from_str(&raw).ok())
		.unwrap_or_default()
}

#[tauri::command]
fn get_settings(app: AppHandle) -> SettingsView {
	let settings = read_settings(&app);
	SettingsView {
		endpoint: settings.endpoint,
		api_key: String::new(),
		model: settings.model,
		has_api_key: !settings.api_key.trim().is_empty(),
	}
}

#[tauri::command]
fn save_settings(app: AppHandle, settings: Settings) -> Result<(), String> {
	let path = settings_path(&app)?;
	if let Some(parent) = path.parent() {
		fs::create_dir_all(parent).map_err(|e| format!("Could not create config directory: {e}"))?;
		#[cfg(unix)]
		set_permissions(parent, 0o700)
			.map_err(|e| format!("Could not secure config directory: {e}"))?;
	}
	let existing = read_settings(&app);
	let api_key = if settings.api_key.trim().is_empty() {
		existing.api_key
	} else {
		settings.api_key.trim().to_string()
	};
	let payload = Settings {
		endpoint: settings.endpoint.trim().to_string(),
		api_key,
		model: settings.model.trim().to_string(),
	};
	let encoded =
		serde_json::to_string_pretty(&payload).map_err(|e| format!("Could not encode settings: {e}"))?;
	fs::write(&path, encoded).map_err(|e| format!("Could not write settings: {e}"))?;
	#[cfg(unix)]
	set_permissions(&path, 0o600).map_err(|e| format!("Could not secure settings file: {e}"))?;
	Ok(())
}

#[tauri::command]
async fn generate(app: AppHandle, request: GenerateRequest) -> Result<GenerateResult, String> {
	let settings = read_settings(&app);
	if settings.endpoint.trim().is_empty()
		|| settings.api_key.trim().is_empty()
		|| settings.model.trim().is_empty()
	{
		return Err("API connection is not configured.".to_string());
	}

	let (system, user_prefix) = build_prompt(&request.mode, &request.tone);
	let user_content = format!("{user_prefix}\n\n{}", request.input);

	let response = reqwest::Client::new()
		.post(chat_completions_url(&settings.endpoint))
		.bearer_auth(settings.api_key.trim())
		.json(&serde_json::json!({
			"model": settings.model.trim(),
			"messages": [
				{ "role": "system", "content": system },
				{ "role": "user", "content": user_content },
			],
			"temperature": 0.2,
		}))
		.send()
		.await
		.map_err(|e| format!("Network error: {e}"))?;

	let status_ok = response.status().is_success();
	let body: serde_json::Value = response.json().await.unwrap_or(serde_json::Value::Null);

	if status_ok {
		if let Some(output) = body
			.pointer("/choices/0/message/content")
			.and_then(|value| value.as_str())
		{
			return Ok(GenerateResult {
				ok: true,
				output: Some(output.to_string()),
				meta: Some(build_meta(&body, &settings)),
				message: None,
			});
		}
	}

	let message = body
		.pointer("/error/message")
		.and_then(|value| value.as_str())
		.or_else(|| body.get("message").and_then(|value| value.as_str()))
		.or_else(|| body.get("code").and_then(|value| value.as_str()))
		.unwrap_or("Something went wrong.")
		.to_string();

	Ok(GenerateResult {
		ok: false,
		output: None,
		meta: None,
		message: Some(message),
	})
}

fn main() {
	tauri::Builder::default()
		.invoke_handler(tauri::generate_handler![
			get_settings,
			save_settings,
			generate
		])
		.run(tauri::generate_context!())
		.expect("error while running Nota");
}
