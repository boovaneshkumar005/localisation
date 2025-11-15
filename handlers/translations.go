package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

var (
	bundle     *i18n.Bundle
	messageIDs []string // Store all message IDs from English file
)

// MessageFile represents the structure of our translation JSON files
type MessageFile []struct {
	ID          string `json:"id"`
	Translation string `json:"translation"`
}

// InitBundle initializes the i18n bundle with translation files
func InitBundle() error {
	bundle = i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	// Load all translation files
	languages := []string{"en", "ta", "hi"}
	for _, lang := range languages {
		filePath := filepath.Join("locales", fmt.Sprintf("%s.json", lang))
		_, err := bundle.LoadMessageFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to load translation file %s: %w", filePath, err)
		}
	}

	// Load English file to extract all message IDs
	enFilePath := filepath.Join("locales", "en.json")
	data, err := os.ReadFile(enFilePath)
	if err != nil {
		return fmt.Errorf("failed to read English translation file: %w", err)
	}

	var messages MessageFile
	if err := json.Unmarshal(data, &messages); err != nil {
		return fmt.Errorf("failed to parse English translation file: %w", err)
	}

	// Extract all message IDs
	messageIDs = make([]string, 0, len(messages))
	for _, msg := range messages {
		messageIDs = append(messageIDs, msg.ID)
	}

	return nil
}

// GetTranslations handles GET /translations/{lang}
// Returns translation JSON for the requested language, or falls back to English
func GetTranslations(w http.ResponseWriter, r *http.Request) {
	// Extract language from URL path
	lang := r.PathValue("lang")
	if lang == "" {
		http.Error(w, "Language parameter is required", http.StatusBadRequest)
		return
	}

	// Parse language tag
	langTag, err := language.Parse(lang)
	if err != nil {
		// If parsing fails, default to English
		langTag = language.English
	}

	// Create localizer for the requested language
	localizer := i18n.NewLocalizer(bundle, langTag.String())
	enLocalizer := i18n.NewLocalizer(bundle, language.English.String())

	translations := make(map[string]string)

	// Get translations for all message IDs
	for _, msgID := range messageIDs {
		// Try to get translation for requested language
		translation, err := localizer.Localize(&i18n.LocalizeConfig{
			MessageID: msgID,
		})
		if err != nil {
			// If translation not found, fallback to English
			translation, err = enLocalizer.Localize(&i18n.LocalizeConfig{
				MessageID: msgID,
			})
			if err != nil {
				continue // Skip if even English translation is missing
			}
		}
		translations[msgID] = translation
	}

	// Set content type and return JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Write JSON response
	if err := json.NewEncoder(w).Encode(translations); err != nil {
		http.Error(w, "Error encoding JSON response", http.StatusInternalServerError)
		return
	}
}
