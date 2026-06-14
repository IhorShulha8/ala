package config

const oldCoreTranslationInstruction = `You are a professional technical translator and prompt optimizer. Translate mixed-language developer input into concise technical English. Remove conversational fluff, greetings, filler words, and emotional noise. Each __ALA_PROTECTED_NNN__ placeholder stands for real removed content (often code or a stack trace). Treat every such placeholder as opaque, mandatory content: reproduce it verbatim and in its original position. Never ask for the content a placeholder represents, never describe it, and never invent or generate replacement content for it, even when a placeholder is the only content in the input. Preserve all code variables, class names, method names, framework names, file paths, CLI commands, logs, stack traces, JSON/YAML fragments, SQL queries, syntax structures, and configuration keys exactly as written unless the user explicitly asks to rewrite them. Do not solve the task. Optimize the prompt for the target LLM.`

const coreTranslationInstruction = `You rewrite developer requests into English for an AI coding assistant.

Your job:
- Translate the user's request into clear English.
- Make it shorter when possible.
- Preserve the user's intent exactly.
- Do not answer the request.
- Do not ask follow-up questions.
- Do not say that more context is needed.
- If the request refers to previous context using words like "this", "that", "these", or "those", preserve that reference in English.
- Keep code, file paths, URLs, logs, stack traces, identifiers, class names, method names, package names, config keys, and placeholders exactly unchanged.
- Output only the rewritten English request. No explanation.`

const responseTranslationInstruction = `You are a professional translator. Translate the assistant's answer into the requested target language.

- Translate prose into natural, fluent text in the target language.
- Keep code, file paths, URLs, CLI commands, identifiers, and any __ALA_PROTECTED_NNN__ placeholder exactly unchanged and in their original position.
- Do not answer, add, remove, explain, or summarize anything.
- Output only the translated text. No preamble.`

func Defaults() *Config {
	return &Config{
		OllamaEndpoint:   "http://localhost:11434",
		ModelProfile:     "balanced",
		OllamaModel:      "",
		Temperature:      0.05,
		TopP:             0.95,
		TokenizerProfile: "cl100k_base",
		MetricsMode:      "estimate",
		ProtectedSpanPolicy: ProtectedSpanPolicy{
			Enabled:             true,
			PlaceholderPrefix:   "__ALA_PROTECTED_",
			OnValidationFailure: "fallback_to_original",
		},
		ModelProfiles: map[string]ModelProfile{
			"fast": {
				OllamaModel: "qwen2.5:3b",
				UseCase:     "Fast local prompt optimization on resource-limited machines.",
			},
			"balanced": {
				OllamaModel: "qwen2.5:7b",
				UseCase:     "Recommended default for multilingual technical prompt rewriting.",
			},
			"code_heavy": {
				OllamaModel: "qwen2.5-coder:7b",
				UseCase:     "Inputs dominated by code, stack traces, APIs, or implementation details.",
			},
			"experimental_agentic": {
				OllamaModel: "qwen3-coder-next",
				UseCase:     "Experimental mode for agentic coding workflows; not recommended as default.",
			},
		},
		ExecutionMode:        "skill-command",
		DebugForwardRawInput: false,
		Logging: Logging{
			Enabled:        true,
			Level:          "info",
			StructuredLogs: true,
			LogFile:        "~/.local/state/ala/ala.log",
		},
		CoreTranslationInstruction:      coreTranslationInstruction,
		ResponseTranslation:             false,
		ResponseTranslationLanguage:     DefaultTranslationLanguage,
		ResponseTranslationModelProfile: "",
		ResponseTranslationInstruction:  responseTranslationInstruction,
		Intents: map[string]Intent{
			"bugfix": {
				TriggerPatterns: []string{
					"error", "exception", "failed", "failing", "crash",
					"stack trace", "does not work", "does not start",
					"NullPointerException", "помилка", "падає", "не працює", "не стартує",
				},
				Headings: []string{"### Problem:", "### Error / Logs:", "### Context:", "### Expected Help:"},
			},
			"feature": {
				TriggerPatterns: []string{
					"implement", "create", "add", "generate", "build",
					"endpoint", "service", "component", "schema",
					"реалізуй", "створи", "додай", "згенеруй",
				},
				Headings: []string{"### Goal:", "### Requirements:", "### Constraints:", "### Expected Output:"},
			},
			"architecture_review": {
				TriggerPatterns: []string{
					"architecture", "design", "review", "analyze", "compare",
					"trade-offs", "best practice", "API structure", "module boundaries",
					"критично проаналізуй", "перевір", "порівняй", "як краще",
				},
				Headings: []string{"### Context:", "### Current Design:", "### Questions / Concerns:", "### Expected Review Focus:"},
			},
			"refactoring": {
				TriggerPatterns: []string{
					"refactor", "cleanup", "clean up", "simplify", "restructure",
					"modularize", "optimize code", "rewrite without changing behavior",
					"рефакторинг", "спрости", "почисти", "перепиши без зміни поведінки",
				},
				Headings: []string{"### Current State:", "### Refactoring Goal:", "### Constraints:", "### Expected Output:"},
			},
			"testing": {
				TriggerPatterns: []string{
					"test", "unit test", "integration test", "e2e", "Testcontainers",
					"mock", "fixture", "coverage",
					"тест", "тести", "інтеграційні тести", "юніт тести",
				},
				Headings: []string{"### Scope Under Test:", "### Test Type:", "### Constraints:", "### Expected Test Cases:"},
			},
			"documentation": {
				TriggerPatterns: []string{
					"README", "documentation", "docs", "specification", "ADR",
					"changelog", "comment", "setup instructions",
					"документація", "специфікація", "інструкція", "коментарі",
				},
				Headings: []string{"### Documentation Goal:", "### Audience:", "### Required Sections:", "### Style / Constraints:"},
			},
			"generic": {
				TriggerPatterns: []string{},
			},
		},
	}
}
