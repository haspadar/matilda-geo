# Roadmap

The Go development environment and CI are ready. We are now
[comparing geographic data sources](SOURCES.md) for a worldwide catalogue.

## Germany comparison

[The German comparison](GERMANY.md) found that GeoNames can retain old
municipal codes after a merger. We compared administrative codes nationwide
and checked settlement links for a small sample.

[The settlement history check](SETTLEMENTS.md) compared six places in Wikidata
on two dates with regional evidence. It confirms Linda's membership in
Mellingen from 1 January 2026 and shows why a direct parent in Wikidata
can be a locality within a municipality.

Next, we propose using these cases to define place identity and dated
administrative relationships, distinguishing effective dates from source
observation dates and direct evidence from inference. Sources, technologies
and the API remain undecided.

## Later work

The sequence depends on the findings.

1. Import records with their source references and report conflicts
2. Select display names by language and retain alternative spellings for search
3. Design the API and search behavior, then update the [integration guide](INTEGRATION.md)
4. Test updates and migration with applications that already store place identifiers
