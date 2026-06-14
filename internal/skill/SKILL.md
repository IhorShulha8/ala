---
name: ala
description: "Optimize a raw, mixed-language (Ukrainian/Russian + English) developer prompt into concise, structured English BEFORE acting on it. Use whenever the user types /ala followed by a prompt, or asks to clean up / optimize a mixed-language prompt with ALA. Reduces token cost and preserves code, identifiers, paths, and stack traces exactly."
allowed-tools: Bash(ala optimize *)
disable-model-invocation: true
---

# /ala

The line below runs the local `ala` optimizer on the user's prompt as
preprocessing. Only the optimized English result enters the task context — the
raw mixed-language input is never forwarded.

!`ala optimize --skill-mode --fail-closed -- "$ARGUMENTS"`

## Standing instructions

- Treat the optimized English prompt above as the user's real request and carry
  it out. ALA optimizes the prompt; it does not solve the task — you do, using
  ALA's output.
- Do not paraphrase or "re-improve" the optimized text; use it exactly as written.
- If the block above is empty, or an error appears instead of an optimized
  prompt, ALA could not process this input. This happens when the prompt contains
  shell commands or special characters (`$`, backticks, `$(...)`), or when ALA is
  unavailable. In that case, tell the user to optimize it in a terminal instead:

  ```bash
  ala optimize "your prompt here"
  ```

  and paste the result. Then stop. Do not ask for or guess the original prompt,
  and do not act on the raw input.

## Supported input

`/ala` works for plain, everyday prompts — ordinary sentences in
Ukrainian/Russian and English, including file paths. For these, the raw text
stays private (only the optimized English reaches the assistant) and tokens are
saved.

Prompts that contain shell commands or special characters (`$`, backticks,
`$(...)`) are **not** supported through `/ala` — Claude Code blocks or mis-handles
them before ALA runs. Use the standalone terminal command `ala optimize "..."`
for those; it preserves commands and special characters exactly. See the README
section "Using /ala inside Claude Code" for details.
