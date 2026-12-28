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

## Next steps

Next, design the import with source references, observation dates and
claim evidence, preserving candidate matches, inferences and conflicts.
Later steps depend on those findings.

1. Import records with their source references and report conflicts
2. Select display names by language and retain alternative spellings for search
3. Design the API and search behavior, then update the [integration guide](INTEGRATION.md)
4. Test updates and migration with applications that already store place identifiers
