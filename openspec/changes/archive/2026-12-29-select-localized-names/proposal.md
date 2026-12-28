## Why

Applications need a display name even when a translation is missing. A
spelling used to match records may omit qualifiers or be an alias, so it
cannot safely stand in for a translated label.

## What Changes

- Select a display label and report the language actually used
- Preserve labels and aliases as search inputs with their original attribution
- Exercise the rules on six Wikidata items at both German comparison cutoffs

## Capabilities

### New Capabilities

- `localized-names` — Localized display names and traceable search spellings

## Impact

An offline Go command uses a bounded selection of Wikidata names. It
does not run a search engine, change matching decisions or expose an API.
