package config

type Config struct {
	Exec    ExecConfig   `yaml:"exec"`
	LLMApi  LLMApiConfig `yaml:"llm_api"`
	Prompts PromptSet    `yaml:"prompts"`
}

type ExecConfig struct {
	Python string `yaml:"python"`
	Pdoc   string `yaml:"pdoc"`
}

type LLMApiConfig struct {
	BaseURLs BaseURLsLLM `yaml:"base_urls"`
}

type BaseURLsLLM struct {
	Image       string `yaml:"image"`
	Explanation string `yaml:"explanation"`
}

type PromptSet struct {
	Explanation ExplanationPrompt `yaml:"explanation"`
	Image       ImagePrompt       `yaml:"image"`
}

type ExplanationPrompt struct {
	System string `yaml:"system"`
	User   string `yaml:"user"` // make sure to include <<<PAGE_TEXT>>> in the user prompt which will be replaced by the actual chapter text
}

type ImagePrompt struct {
	System string `yaml:"system"`
	User   string `yaml:"user"` // make sure to include <<<PARAGRAPH_TEXT>>> in the user prompt which will be replaced by the actual paragraph text
}
