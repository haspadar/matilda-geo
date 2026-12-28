# Roadmap

The Go development environment and CI are ready. We are now
[comparing geographic data sources](SOURCES.md) for a worldwide catalogue.

## Germany comparison

[The German comparison](GERMANY.md) found that GeoNames can retain old
municipal codes after a merger. We compared administrative codes nationwide
and checked settlement links for a small sample.

Next, we propose checking those settlements against Wikidata revisions and
a regional register. Can either source confirm when each settlement changed
municipalities? The choice of sources remains open.

## Later work

The sequence depends on the findings.

1. Define how to identify places and represent administrative relationships over time
2. Import records with their source references and report conflicts
3. Select display names by language and retain alternative spellings for search
4. Design the API and search behavior, then update the [integration guide](INTEGRATION.md)
5. Test updates and migration with applications that already store place identifiers
