# BrewQA web design

Give visitors something concrete to try before asking them to install a tool. Keep the cup, the checkmark, the real café screenshots and the local DM Sans face. A sample check on the homepage connects the outcome a visitor sees to the code they can run on their own machine.

## Shared system

- Use the tokens in [app/tokens.css](app/tokens.css). White and pale blue separate tasks. Ink is for titles, muted ink for explanations and blue for the primary action and links.
- Pair green, amber and red with a written outcome. Show the expected value alongside what happened. Keep sample responses distinct from local results.
- Use sentence case, short paragraphs and concrete labels. Name the file, what to do with it and how to recognize success. Define unfamiliar terms at the first step that needs them.
- A single header and footer connect the examples, packages, guides, report viewer and community. The homepage uses the cup and a working sample. Other routes lead with the visitor's task.
- Use the shared Guide component for reading pages. Its section list drives a desktop index and a compact phone index. Use one h1 in the first section, h2 for subsequent sections and stable, descriptive anchor IDs.
- Use the Code component for a copyable block, inline code for literals and native details for optional material. Show essential steps without requiring a disclosure. Leave commands as text. The site never runs them.
- Use Next links for internal pages. Give the primary action a solid blue button. Keep related actions as text links. Respect focus rings, keyboard navigation, high zoom, reduced motion and narrow screens.
- Keep diagrams and samples local. Do not add analytics, uploads, third-party fonts or a network request to run an example.
