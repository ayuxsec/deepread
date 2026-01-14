package config

import (
	"deepread/pkg/config/prompts"
	"os"
	"path"
)

var home = os.Getenv("HOME")

func DefaultConfig() Config {
	return Config{
		Exec: ExecConfig{
			Python: path.Join("/usr/bin/python3"),
			Pdoc:   path.Join(home, ""),
		},
		Prompts: PromptSet{
			Explanation: ExplanationPrompt{
				System: prompts.ExplanationSystemPrompt,
				User:   prompts.ExplanationUserPrompt,
			},
			Image: ImagePrompt{
				System: prompts.ImageSystemPrompt,
				User:   prompts.ImageUserPrompt,
			},
		},
	}
}
