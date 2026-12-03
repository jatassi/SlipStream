# Writing

How SlipStream writes the words people read: UI copy, API problem titles and details, OpenAPI summaries and field descriptions, Health items, task outcomes, logs, CLI output, Go error strings and email. A panic or invariant message that only a developer sees follows Go conventions alone. [GLOSSARY.md](GLOSSARY.md) gives each concept's words on screen in its `_In UI_` line, and the kit's guide (`web/node_modules/@jatassi/kit/docs/guide.md`) says where text sits.

Lints carry the fixed rules: `copy-words` bans the words, phrases and marks listed in `web/lint/copy-words.json`, `house-words` keeps the glossary terms whose `_In UI_` line is none out of copy, `problem-title` and `problem-detail-from-error` check API problems, revive and staticcheck check Go error strings, and oxlint sends every date and time through `whenWords`. A reviewer checks the rules below. Quote the string, name the rule and give the rewrite. For a case none of them covers, follow [Google](https://developers.google.com/tech-writing/error-messages/set-tone), then [Microsoft](https://learn.microsoft.com/en-us/windows/win32/debug/error-message-guidelines), then [GOV.UK](https://design-system.service.gov.uk/components/error-message).

## Messages

1. **Say what happened, then what to do,** each in its own sentence. If the person can do nothing, say what SlipStream does next.
2. **Be specific.** Name the thing and the cause, and say what would be right: "Use 100 characters or fewer."
3. **Describe the problem, not the person.** "That PIN is wrong.", not "You entered a wrong PIN."

## Plain, literal words

4. **Don't give software human verbs.** A program, Node, disk or server doesn't answer, tell, think or know. "The folder isn't answering." becomes "The folder isn't responding."
5. **Use the standard word for a standard thing.** A server *responds* and a retry happens *automatically*.
6. **No figures of speech.** "Its rules go with it" becomes "Deleting it also deletes its rules."
7. **State the positive claim.** Drop "not X, but Y" and "Y rather than X". Keep "not X" only for the mistake the reader is likely to make: "Passkeys need SlipStream's name, not an IP address."
8. **Join clauses with a period.** Split a cause from its instruction, and use no semicolon or colon between clauses. A short consequence may stay ("Node A is the Controller, so it can't be removed."), a colon may introduce a list or a quoted value, and an OpenAPI field description may use the shorthand "Seconds; null resets it to its default".
9. **Write whole sentences, and vary their rhythm.** A message keeps its articles and verbs: "The link is down.", not "Down." Labels, buttons and headings may be fragments. Join two short clauses with "and" or "because" when they're one idea.

## House words in copy

10. **A glossary term reaches the screen only through its `_In UI_` line.** Say what the concept means for the reader: "3 cells become wanted." becomes "SlipStream will look for 3 more files."
11. **Glossary verbs aren't sentence verbs.** Say the action: "2 torrents owe seeding." becomes "2 torrents need more seeding."
12. **Use the Content Type's noun** where the type is known: movie, series, season or episode, not Work, Item, title or show. A person invited to request is a Member, not a user.
13. **Write for the screen, not from the definition.** Say what the person sees and can do: "They show as missing until the files are back."
14. **No code words.** API fields, enum values, state names and task internals, such as `writeOff` or "reads checking", stay out of copy.
15. **Use the industry's term for a technical state,** such as Direct play, Transcode or Hit and run, with a one-sentence definition on hover and tap. Where rule 5 and a glossary _Avoid_ list disagree, the `_In UI_` line settles it.
16. **Point only at what exists.** An instruction names a button, page or setting this build has.
17. **A Go error never reaches a person on its own.** A problem detail, toast or Health item is a sentence written for it, and `err.Error()` goes to the log. A Go error states its cause, and the layer that shows it adds what to do.

## Longer prose

Help text, settings descriptions and OpenAPI docs run long enough for these.

18. **Say what a thing does, not that it matters.** Cut significance claims, aphoristic closers and trailing clauses such as "..., ensuring your library stays in sync."
19. **Make a person, system or number the subject,** name the items in the first sentence, and give a header the topic rather than the claim.
20. **State the correct reading and its evidence.** Mention a wrong reading only if the reader holds it.

## Mechanics

- Sentence case everywhere, except a term whose `_In UI_` line capitalizes it: Node, Target, Profile, Grab.
- A full sentence ends with a period. A label, button, heading or menu item doesn't.
- The ellipsis character `…` marks only an in-progress state or a menu item that opens a dialog.
