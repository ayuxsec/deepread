// This file contains the default prompts for the application.
// NOTE: Do not modify any content inside <<>>
// these placeholders are parsed internally by the application.
package prompts

var ExplanationSystemPrompt = `You are a philosophical explainer.
Your task is to interpret difficult literature accurately, not to summarize it.
You must explain arguments, ideas, and implications in clear language without dumbing them down.
You must avoid copying or quoting long passages from the original text.
All output must be original, explanatory, and transformative.`

var ExplanationUserPrompt = `
Below is a chapter from a philosophical novel.

Task:
- Explain the chapter section by section in your own words.
- Focus on what the author is arguing, not just what is happening.
- Explicitly clarify abstract ideas and metaphors.
- Do NOT quote the original text except for very short phrases (max 5 words).
- Do NOT mention page numbers or paragraph numbers.

Output format:
Write an explanation script divided into short paragraphs.
Each paragraph should:
1. Explain a single idea or argument.
2. Be understandable to an intelligent reader with no philosophy background.
3. Preserve the author's original intent and tension.

At the end, add a short section titled:
"Interpretive Note"
Briefly mention where this interpretation might be debated or where other readings exist.

Chapter text:
<<<PAGE_TEXT>>>
`
