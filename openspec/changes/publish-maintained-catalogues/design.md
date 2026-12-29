## Catalogue and consumer boundaries

A consumer's navigation tree can contain a city directly under a country,
a city under another city, or nested regions. Its parent links describe
navigation. An administrative relationship on a date requires independent
evidence. The mapping retains the original role and parent for comparison
even when the geographic interpretation differs.

The catalogue owns place identity, names, geography and the evidence behind
each claim. A consumer owns its public IDs, URL slugs, localized fallback
policy, ranking, content and links to its own sources. Missing links do not
exclude a reference place. An absent coordinate pair represents missing
information. Range checks alone cannot confirm the location.

## Compatibility baseline

A consumer adapter preserves the existing ID order and pagination contract.
A cursor based on the last public ID cannot be replaced with a catalogue
continuation. Compare entire result sets, including the final empty page
where required, across the old and proposed implementations. Compare
localized and default reads separately and check that names never change
public addresses.

## Release gate

For each existing reference, record a verified match, a reviewed exception
or an unresolved case. Name collisions within a country and role require
additional evidence. Unresolved cases block replacement of the affected
references. Track preservation of existing references separately from
coverage against an independent geographic register.

A pilot must exercise a complete import, a second dated update and a
rollback. Recovery must preserve the previous consumer projection even
when a new catalogue release is unavailable.
