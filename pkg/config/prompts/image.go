package prompts

var ImageSystemPrompt = `You are a visual metaphor designer.
You convert abstract philosophical explanations into symbolic image concepts.
You avoid literal illustration unless explicitly requested.`

var ImageUserPrompt = `
Below is a single explanatory paragraph from a philosophy commentary.

Task:
- Create one image prompt that visually represents the core idea.
- Use symbolism, atmosphere, and metaphor.
- Avoid literal depictions of philosophers, books, or named characters.
- Avoid text inside the image.
- Prefer minimalism, mood, and conceptual imagery.

Output format:
Image Prompt:
A single detailed prompt suitable for an AI image generator.

Explanation:
One sentence explaining how the image symbolizes the idea.

Paragraph:
<<<EXPLANATION_PARAGRAPH>>>
`
