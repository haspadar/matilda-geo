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
it. Data providers, storage and the API remain undecided.

The [offline trial](IMPORT.md) compares projected German municipal codes,
checks observation provenance and expected counts, and reports candidate
matches, unmatched codes, ambiguity and input collisions. It does not persist
data, establish place identity or resolve settlement membership conflicts.

The separate [settlement trial](SETTLEMENTS.md#repeating-the-check) now
compares bundled GeoNames records with the six dated Wikidata items. It
separates direct settlement links, administrative links, deprecated links
and name-and-distance candidates. Regional directory evidence remains dated
independently, and candidate code differences remain conditional.

The [name trial](NAMES.md) now selects a display label by language and reports
German fallback when a translation is missing. It preserves labels and aliases
with their source language and role at each cutoff for future search, without
changing settlement matches.

## Next steps

1. Extend the small settlement trial to broader evidence-backed place matching
   and relationship claims under the [import requirements](openspec/specs/record-import/spec.md)
2. Design the API and search behavior, then update the [integration guide](INTEGRATION.md)
3. Test updates and migration with applications that already store place identifiers
