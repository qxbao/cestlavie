# Content is declarative data, not code

Events, decision cards, Realms and Judgment rules are YAML files in `content/` following a schema; conditions are written in expr-lang and outcomes are probability tables of consequences; a linter checks broken references and events that can never fire. Only heavy statistical systems (mortality, income, birthplace, war) are Go code reading data tables. Reason: content volume is the main value of the game and will be drafted in bulk with LLMs then human-reviewed; 1in8b embeds its content in JS, which makes it hard to check, hard to balance and repetitive.

## Consequences

- Content is versioned; a Life stores its content version for replay (see ADR 0001).
- No runtime LLM content generation.
