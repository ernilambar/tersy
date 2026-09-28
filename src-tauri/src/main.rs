use std::fs;
use std::path::PathBuf;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager};

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
struct Settings {
	#[serde(rename = "apiUrl", default)]
	api_url: String,
	#[serde(default)]
	username: String,
	#[serde(default)]
	password: String,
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
fn get_settings(app: AppHandle) -> Settings {
	read_settings(&app)
}

#[tauri::command]
fn save_settings(app: AppHandle, settings: Settings) -> Result<(), String> {
	let path = settings_path(&app)?;
	if let Some(parent) = path.parent() {
		fs::create_dir_all(parent).map_err(|e| format!("Could not create config directory: {e}"))?;
	}
	let payload = Settings {
		api_url: settings.api_url.trim().to_string(),
		username: settings.username.trim().to_string(),
		password: settings.password.trim().to_string(),
	};
	let encoded =
		serde_json::to_string_pretty(&payload).map_err(|e| format!("Could not encode settings: {e}"))?;
	fs::write(path, encoded).map_err(|e| format!("Could not write settings: {e}"))
}

#[tauri::command]
async fn generate(app: AppHandle, request: GenerateRequest) -> Result<GenerateResult, String> {
	let settings = read_settings(&app);
	if settings.api_url.is_empty() || settings.username.is_empty() || settings.password.is_empty() {
		return Err("API connection is not configured.".to_string());
	}

	let response = reqwest::Client::new()
		.post(&settings.api_url)
		.basic_auth(&settings.username, Some(&settings.password))
		.json(&serde_json::json!({
			"input": request.input,
			"tone": request.tone,
			"mode": request.mode,
		}))
		.send()
		.await
		.map_err(|e| format!("Network error: {e}"))?;

	let status_ok = response.status().is_success();
	let body: serde_json::Value = response.json().await.unwrap_or(serde_json::Value::Null);

	if status_ok {
		if let Some(output) = body.pointer("/data/output").and_then(|value| value.as_str()) {
			return Ok(GenerateResult {
				ok: true,
				output: Some(output.to_string()),
				meta: body.pointer("/data/meta").cloned(),
				message: None,
			});
		}
	}

	let message = body
		.get("message")
		.and_then(|value| value.as_str())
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
