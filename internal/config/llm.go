package config

type LLMConfig struct {
	APIKey string
	BaseURL string
	Model string
}

func LoadLLMConfig() LLMConfig {

	return LLMConfig{
		APIKey: getEnv(
			"LLM_API_KEY",
			"",
		),

		BaseURL: getEnv(
			"LLM_BASE_URL",
			"https://api.openai.com/v1",
		),

		Model: getEnv(
			"LLM_MODEL",
			"gpt-4o-mini",
		),
	}
}