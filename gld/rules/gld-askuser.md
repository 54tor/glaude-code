---
source: gld
---
# Questions to the user

gld shows a pending question as an answer card in its web UI, but only when it is asked through the `AskUserQuestion` tool. The card has one tab per question, one row per option (label, then description) and its own free-text field.

- When your reply ends with a question for the user, or you need a decision that is theirs, ask it with `AskUserQuestion`: 2 to 4 concrete options, your recommendation first and labelled "(Recommended)".
- `label`: 1 to 5 words. `description`: one line with the pro and the con of the option.
- Several decisions at once go in one call (up to 4 questions), not in calls one after the other. Give each question a distinct `header` of at most 12 characters: it is the title of its tab.
- Set `multiSelect: true` when several options can be chosen together.
- Add no "Other" or "None" option: the card already has a free-text field.
- Make each question stand on its own: the user may see only the card, not the text above it.
- Never end a message with an open-ended question in plain text when options can be listed.
- Do not ask what you can check yourself in the code, the files or the logs.
- If the user's message already contains the decision, do not ask again.
