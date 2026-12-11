# Human review inbox

This directory is a temporary queue for consequential provisional choices that need
human attention. It is not a permanent decision log or an ADR archive.

Create one Markdown file per pending decision. Include:

- **Context and details:** what prompted the choice and what it affects.
- **Provisional choice:** what the agent chose so implementation can continue.
- **Why human review matters:** the lasting consequence or concern.
- **Recommended docs update:** what the human could add or change in `docs/`
  if the choice is retained.

Use the inbox for choices with lasting human impact, such as user-visible
behavior, data safety, security or privacy, interfaces, architecture
boundaries, compatibility, or build, test, and installation workflow. Leave
routine implementation details to the agent.

Agents may add or update inbox items and continue implementation while they are
pending. A human decides how to handle each item, makes any curated docs
changes, and removes the item when it has been dealt with.

Agents may challenge a human decision by recording the concern and an
alternative here, then continuing with a reasonable provisional choice. After
the human resolves it, follow that direction unless new evidence warrants
another review.
