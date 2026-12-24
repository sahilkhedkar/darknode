# Phase 0 interview guide

## Goal

Learn whether small backend teams experience release regressions that ordinary tests miss, how they investigate them, and what would prevent them from using redacted traffic replay.

## Recruiting criteria

Prefer teams that:

- Maintain a backend API.
- Deploy at least monthly.
- Use a Go HTTP service, or a comparable HTTP JSON stack.
- Have fewer than roughly 20 backend engineers.
- Can describe a recent release regression or near miss.

Do not ask for production credentials, customer data, or access to private systems.

## Questions

1. When did a release last break something that tests missed?
2. What broke, and how did you discover it?
3. How long did diagnosis and recovery take?
4. What traffic or test data would have exposed the problem earlier?
5. What do you currently use for replay, shadowing, contract tests, or regression checks?
6. Where does that workflow become difficult or expensive?
7. Would you allow a tool to record redacted API traffic? Why or why not?
8. Which fields would you require to be removed or transformed?
9. Would a pull-request report change whether you ship?
10. What would make setup feel safe and worth trying?
11. Would you try a local open-source tool? What would prevent installation?
12. What would you pay for: hosting, history, team permissions, support, or something else?

## Interview rules

- Ask for concrete recent examples, not general opinions.
- Separate current behavior from desired behavior.
- Record exact objections and words used by the participant.
- Do not pitch the product before questions 1–6.
- Do not collect personal data or confidential production details.
- Ask permission before recording a call; written notes are sufficient.

## Interview summary template

Copy this section into a new file under `docs/interviews/`.

```markdown
# Interview N — YYYY-MM-DD

Team profile: 
Backend stack: 
Deployment frequency: 
Participant consented to notes: yes/no

## Recent regression

- What broke:
- How it was detected:
- Time/cost:

## Current workflow

- Existing tools:
- Replay or shadow testing:
- Main pain:

## Traffic-recording reaction

- Would allow redacted recording: yes/no/uncertain
- Required redactions:
- Main objection:

## Product value

- Would use a PR report: yes/no/uncertain
- Most valuable output:
- Setup limit:
- Hosting/team feature interest:

## Evidence quotes or paraphrases

- 

## Follow-up

- 
```
