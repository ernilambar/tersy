package main

import (
	"strings"
	"testing"
)

func TestDefaultWritingSettings(t *testing.T) {
	settings := defaultSettings()
	if settings.EmailGreeting != "Hi," {
		t.Errorf("EmailGreeting = %q, want %q", settings.EmailGreeting, "Hi,")
	}
	if settings.EmailSignOff != "Regards," {
		t.Errorf("EmailSignOff = %q, want %q", settings.EmailSignOff, "Regards,")
	}
	if settings.CustomInstructions != "" {
		t.Errorf("CustomInstructions = %q, want empty", settings.CustomInstructions)
	}
}

func TestNormalizeWritingFields(t *testing.T) {
	settings := Settings{
		CustomInstructions: "  Keep my slang.\r\nSecond line.  \r\n\r\n",
		EmailGreeting:      "  Hello,\t",
		EmailSignOff:       " Regards,\r\nSam  \r\n",
	}
	if err := normalizeWritingFields(&settings); err != nil {
		t.Fatalf("normalizeWritingFields: %v", err)
	}

	if want := "Keep my slang.\nSecond line."; settings.CustomInstructions != want {
		t.Errorf("CustomInstructions = %q, want %q", settings.CustomInstructions, want)
	}
	if want := "Hello,"; settings.EmailGreeting != want {
		t.Errorf("EmailGreeting = %q, want %q", settings.EmailGreeting, want)
	}
	if want := "Regards,\nSam"; settings.EmailSignOff != want {
		t.Errorf("EmailSignOff = %q, want %q", settings.EmailSignOff, want)
	}
}

func TestNormalizeWritingFieldsKeepsBlanks(t *testing.T) {
	settings := Settings{CustomInstructions: "  ", EmailGreeting: "\r\n", EmailSignOff: ""}
	if err := normalizeWritingFields(&settings); err != nil {
		t.Fatalf("normalizeWritingFields: %v", err)
	}
	if settings.CustomInstructions != "" || settings.EmailGreeting != "" || settings.EmailSignOff != "" {
		t.Errorf("blank fields were not cleared: %+v", settings)
	}
}

func TestCustomInstructionsLength(t *testing.T) {
	settings := Settings{CustomInstructions: strings.Repeat("a", maxCustomInstructions)}
	if err := normalizeWritingFields(&settings); err != nil {
		t.Errorf("exactly %d characters rejected: %v", maxCustomInstructions, err)
	}

	settings = Settings{CustomInstructions: strings.Repeat("a", maxCustomInstructions+1)}
	if err := normalizeWritingFields(&settings); err == nil {
		t.Errorf("%d characters accepted", maxCustomInstructions+1)
	}

	// The limit counts characters, not bytes.
	settings = Settings{CustomInstructions: strings.Repeat("字", maxCustomInstructions)}
	if err := normalizeWritingFields(&settings); err != nil {
		t.Errorf("multibyte characters counted by bytes: %v", err)
	}
}
