package agent

// User-facing output language (display language). artex-global forces the natural
// language the agent shows the user into one of six: English, Vietnamese, Korean,
// Chinese, Spanish, Japanese. The agent's reasoning body (the benchmarked prompt) is
// left alone regardless of language. Only the surface the user reads changes.

// OutputLanguage is the hook the server wires so it can return the output language code
// ("en"/"vi"/"ko"/"zh"/"es"/"ja") chosen from config (ARTEX_LANG, runtime settings KV).
// nil or empty falls back to the default below. The server injects it the same way as
// PromptOverride.
var OutputLanguage func() string

// Default output language when the server has not wired the hook (for example an
// agent package test on its own). Production wires OutputLanguage to the settings
// layer, whose default is English; the other languages are switched in Settings.
const defaultOutputLang = "en"

// SupportedOutputLangs is the list of switchable output language codes.
var SupportedOutputLangs = []string{"en", "vi", "ko", "zh", "es", "ja"}

// normalizeLang narrows a code outside the supported list to the default.
func normalizeLang(code string) string {
	for _, c := range SupportedOutputLangs {
		if c == code {
			return code
		}
	}
	return defaultOutputLang
}

// resolveOutputLang returns the output language code in effect: the server-wired hook
// first, the default otherwise.
func resolveOutputLang() string {
	if OutputLanguage != nil {
		if code := OutputLanguage(); code != "" {
			return normalizeLang(code)
		}
	}
	return defaultOutputLang
}

// langPhrase is how a Chinese-language instruction names "write in this language". The
// native spelling goes in parentheses so the model does not confuse the language.
var langPhrase = map[string]string{
	"vi": "Tiếng Việt",
	"ko": "韩语（한국어）",
	"en": "英语（English）",
	"zh": "中文（简体中文）",
	"es": "西班牙语（Español）",
	"ja": "日语（日本語）",
}

// langBare is the short language name used when an instruction repeats the language.
var langBare = map[string]string{
	"vi": "Tiếng Việt",
	"ko": "韩语",
	"en": "英语",
	"zh": "中文",
	"es": "西班牙语",
	"ja": "日语",
}
