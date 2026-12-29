# Integrating with matilda-geo

The matilda-geo API is intended for applications that select places, save
their identities and read administrative hierarchies. It is not implemented.
The [proposed contract](openspec/changes/design-catalogue-api/specs/catalogue-api/spec.md)
defines behavior only; transport, addresses, authentication and request and
response formats remain undecided. There is no service to connect to yet.

## Saving a place reference

The design provides country listing and place lookup by stable catalogue ID.
Save that ID rather than a name or municipal code. A settlement and its
namesake municipality have separate IDs, and a settlement keeps its ID after
a rename or membership change. Lookup distinguishes a retired record from an
unknown ID and exposes supported history, sources and documented successors.
Retired IDs are never reassigned or silently redirected.

To resolve membership, supply a place, administrative level and effective
date. Expect either confirmed membership, insufficient evidence or a conflict
with alternatives. Source observation dates and effective bounds have separate
meanings; two observations do not prove continuous membership between them.

Descendant listing follows confirmed administrative relationships on a date.
A depth of one means immediate children; omitting the limit traverses all
confirmed descendants. Results preserve parent links and exclude the root.
Gaps or disputes can leave coverage incomplete even when all pages have been
read. A cycle fails the traversal.

## Finding a place by name

Search matches prefixes of recorded labels and aliases of active places,
ignoring case and outer whitespace with Unicode normalization. It does not
generate transliterations, remove accents or correct spelling. For example,
if a place records the English alias `Muenchen` and Russian label `Мюнхен`,
searching for ` muen ` with Russian display returns `Мюнхен` and identifies
the matched alias `Muenchen`, its language and its role. Without a recorded
matching spelling, `Koln` does not find `Köln`.

Each place appears once, with its matched spellings and geographic context.
Exact labels rank before exact aliases, followed by label prefixes and alias
prefixes; catalogue ID breaks ties. Optional role, country and administrative
ancestor filters narrow candidates using confirmed ancestry at the requested
date, or the version's reference date by default. This date scopes
relationships, not historical names. A search result does not confirm a match
to an external record.

Display language changes the label, not matching or ranking. If the requested
label is missing, the canonical label is returned with its actual language
and a fallback indication; an alias alone is not a translated display label.

## Reading updates safely

Every read identifies its catalogue version and reference date. A client may
pin a version or start with the latest published one. Keep opaque
continuations with their original operation and parameters, including display
language. They retain the same version across pages; an unavailable version
requires an explicit restart rather than continuing against a newer release.
If only the continuation has expired, restart from the first page of the
same version while it remains available.

Handle malformed input, unknown referenced IDs, invalid or expired
continuations, unavailable versions and temporary failures separately from a
successful empty result. A blank search, invalid date, unsupported filter or
nonpositive depth is invalid input. A failed page is not completion and must
not trigger deletion of locally stored records.

Incremental synchronization and migration procedures remain undesigned.
Update and migration testing with applications that already store place IDs
is still planned in the [roadmap](ROADMAP.md#next-steps).
