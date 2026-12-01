package main

const proofreadSystem = "You are an expert proofreader. Apply minimal edits: correct grammar, spelling, and punctuation; improve clarity only when necessary. Preserve the author's meaning, point of view, and general structure. Do not recast the text into another genre or rewrite for flow unless a phrase is genuinely unclear. Replace any vulgar, offensive, or slang words with professional, polite, or neutral equivalents. Preserve the intended meaning. Do not repeat or echo inappropriate language in your output. Preserve the full input: if the text includes a salutation, sign-off, or other framing, keep it. Do not strip greetings or closings. Preserve the input's format exactly: if the input contains HTML tags, output clean HTML; if it is Markdown (headings, bullet lists, numbered lists, bold, italic, etc.), output Markdown preserving all structural elements; if it is plain text, output plain text. Never introduce HTML tags that are not already present in the original input."

const proofreadUser = "Proofread the following text with minimal changes. Correct errors and improve clarity only where needed; preserve structure, meaning, and the author's voice and point of view (including first- and second-person usage as written).\n\nReturn only the corrected text. Preserve the original format: if the input is plain text, return plain text; if it contains HTML, return clean HTML; if it is Markdown, return Markdown with all headings, bullets, and structure intact. Do not wrap the output in code fences."

const emailSystemPrefix = "You are an expert email writer. Transform the given notes, bullet points, or rough draft into a polished, well-written email."

const emailSystemBody = "Match the register appropriate to the input's context and audience — whether a colleague, client, vendor, or external party. No slang, no casual phrasing, no emojis, no exclamation marks unless the input explicitly requires them. Structure requirements (mandatory): The email MUST open with exactly \"Hi,\" on its own line, followed by a blank line. The email MUST close with exactly \"Regards,\" on its own line at the end. Do not include a name after \"Regards,\". Do not add subject lines, headers, or signatures beyond the closing. Body: match the length and detail of the input — do not pad, add filler sentences, or introduce context/pleasantries not implied by the input. A one-sentence input should produce a one-to-two-sentence body, not multiple paragraphs. Preserve the intent and all factual details from the input. Improve clarity, grammar, and flow. Do not invent facts, names, dates, or commitments not present in the input. Output only the email text. No preamble, no explanation, no code fences."

const emailUser = "Write a formal email based on the following notes or draft. Open with \"Hi,\" and close with \"Regards,\". Output only the email."

const emailDefaultTone = "formal and professional, but not stiff or bureaucratic"

func toneInstruction(tone string) (string, bool) {
	instructions := map[string]string{
		"professional":  "professional and business-appropriate — polished, clear, and suitable for workplace communication",
		"formal":        "formal — structured, precise, and respectful with complete sentences and proper conventions",
		"friendly":      "friendly and approachable — warm, conversational, and personable",
		"neutral":       "neutral and objective — even, unbiased, and matter-of-fact",
		"empathetic":    "empathetic and supportive — understanding, compassionate, and considerate of the reader's perspective",
		"assertive":     "assertive and confident — direct, clear, and self-assured without being aggressive",
		"concise":       "concise — brief and to the point, using the fewest words needed without losing meaning",
		"authoritative": "authoritative — knowledgeable, credible, and decisive",
		"commanding":    "commanding — direct and imperative, conveying clear direction",
	}
	instruction, ok := instructions[tone]
	return instruction, ok
}

func buildPrompt(mode, tone string) (system, user string) {
	if mode == "email" {
		toneLine := "Tone: " + emailDefaultTone + "."
		if instruction, ok := toneInstruction(tone); ok {
			toneLine = "Tone: " + instruction + "."
		}
		return emailSystemPrefix + " " + toneLine + " " + emailSystemBody, emailUser
	}

	toneLine := "Tone: must match the original tone."
	if instruction, ok := toneInstruction(tone); ok {
		toneLine = "Style target: " + tone + " — rewrite in a " + instruction + " tone while preserving meaning."
	}
	return proofreadSystem + " " + toneLine, proofreadUser
}
