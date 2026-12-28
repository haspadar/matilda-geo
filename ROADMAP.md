# Roadmap

The Go development environment and CI are ready. We are now
[comparing geographic data sources](SOURCES.md) for a worldwide catalogue.

## Proposed experiment in Germany

Compare two dated releases of Germany’s official municipality register with
corresponding GeoNames snapshots. Start with Munich, then include a municipality
with multiple settlements and a documented administrative change.

1. Record the input versions, dates and matching rules so others can repeat the comparison.
2. Match municipalities to administrative units. Check separately which settlements
   belong to each unit. Keep missing and ambiguous links visible on both sides.
3. Repeat the comparison for the second date. Trace changed identifiers, names
   and parent links to supporting evidence or mark them unresolved.

Publish the matches, exceptions and a recommendation on which sources to test
next. This sample can expose matching errors. Worldwide coverage needs separate
checks in countries with different administrative systems.

## Later work

The sequence depends on the findings.

1. Define how to identify places and represent administrative relationships over time
2. Import records with their source references and report conflicts
3. Select display names by language and retain alternative spellings for search
4. Design the API and search behavior, then update the [integration guide](INTEGRATION.md)
5. Test updates and migration with applications that already store place identifiers
