package gtranslate

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"
)

// Existing imports and code remain...

// DetectLanguage detects the language of the input text using Google Translate unofficial API.
func DetectLanguage(text string) (string, error) {
	client := http.DefaultClient
	client.Timeout = 20 * time.Second

	text = url.PathEscape(text)
	uri := fmt.Sprintf("https://translate.googleapis.com/translate_a/single?client=gtx&sl=auto&tl=en&dt=ld&dj=1&q=%s", text)

	resp, err := client.Get(uri)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bad response: %d", resp.StatusCode)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// Response example: {"src":"en", ...}
	var result struct {
		Src string `json:"src"`
	}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}

	if result.Src == "" {
		return "", fmt.Errorf("could not detect language")
	}

	return result.Src, nil
}

// SupportedLanguages returns a map of common ISO language codes and their English names.
func SupportedLanguages() map[string]string {
	return map[string]string{
		"af": "Afrikaans",
		"ar": "Arabic",
		"bg": "Bulgarian",
		"bn": "Bengali",
		"ca": "Catalan",
		"zh-CN": "Chinese (Simplified)",
		"zh-TW": "Chinese (Traditional)",
		"hr": "Croatian",
		"cs": "Czech",
		"da": "Danish",
		"nl": "Dutch",
		"en": "English",
		"et": "Estonian",
		"fi": "Finnish",
		"fr": "French",
		"de": "German",
		"el": "Greek",
		"gu": "Gujarati",
		"he": "Hebrew",
		"hi": "Hindi",
		"hu": "Hungarian",
		"is": "Icelandic",
		"id": "Indonesian",
		"it": "Italian",
		"ja": "Japanese",
		"kn": "Kannada",
		"ko": "Korean",
		"lv": "Latvian",
		"lt": "Lithuanian",
		"mk": "Macedonian",
		"ms": "Malay",
		"mr": "Marathi",
		"no": "Norwegian",
		"pl": "Polish",
		"pt": "Portuguese",
		"ro": "Romanian",
		"ru": "Russian",
		"sr": "Serbian",
		"sk": "Slovak",
		"sl": "Slovenian",
		"es": "Spanish",
		"sw": "Swahili",
		"sv": "Swedish",
		"ta": "Tamil",
		"te": "Telugu",
		"th": "Thai",
		"tr": "Turkish",
		"uk": "Ukrainian",
		"ur": "Urdu",
		"vi": "Vietnamese",
		"cy": "Welsh",
	}
}

