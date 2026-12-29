# Roadmap

The Go development environment and CI are ready. The
[source comparison](SOURCES.md) and German examples now inform the
[place identity model](MODEL.md) for a worldwide catalogue.

## Germany comparison

[The German comparison](GERMANY.md) found that GeoNames can retain old
municipal codes after a merger. We compared administrative codes nationwide
and checked settlement links for a small sample.

[The settlement history check](SETTLEMENTS.md) compared six places in Wikidata
on two dates with regional evidence. It confirms Linda's membership in
Mellingen from 1 January 2026 and shows why a direct parent in Wikidata
can be a locality within a municipality.

The model separates settlement identity from municipal membership and
records when a change took effect independently of when a source reported
it. Data providers and storage remain undecided. The
[proposed API behavior](INTEGRATION.md) covers stable references, dated
membership, hierarchy traversal and name search. Transport, authentication
and implementation remain open; the API is not available.

The [offline trial](IMPORT.md) compares projected German municipal codes,
checks observation provenance and expected counts, and reports candidate
matches, unmatched codes, ambiguity and input collisions. It does not persist
data, establish place identity or resolve settlement membership conflicts.

The separate [settlement trial](SETTLEMENTS.md#repeating-the-check) now
preserves the six-item baseline and offers an expanded mode with all 16 German
capital seats and nine populated places in the selected Weimarer Land
municipalities at both cutoffs. It separates direct settlement links,
administrative links, deprecated links and name-and-distance candidates.
Regional directory evidence remains dated independently, candidate code
differences remain conditional, and capital code checks use explicit
code-only register evidence. This selected sample does not establish
nationwide match rates.

The [name trial](NAMES.md) now selects a display label by language and reports
German fallback when a translation is missing. It preserves labels and aliases
with their source language and role at each cutoff for future search, without
changing settlement matches.

## Next steps

1. Choose transport and access rules, then implement the proposed API behavior
   and add verified connection examples to the [integration guide](INTEGRATION.md)
2. Design and test catalogue updates and migration with applications that
   already store place identifiers
