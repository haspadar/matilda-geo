# catalogue-api Specification

## Purpose

Define how applications read stable place references and search recorded names.

## Requirements

### Requirement: Read countries and places by stable identity

The country list SHALL return active countries with catalogue IDs and
available ISO country codes. Place lookup by catalogue ID SHALL distinguish
a known retired place from an unknown ID. A place summary SHALL include its
stable ID, geographic role, display name and known country context. Lookup
SHALL also expose status, supported history, source references and any
documented successors. A retired ID SHALL NOT be reassigned or silently
redirected.

#### Scenario: An application refreshes a saved place

- **WHEN** a settlement changes name or municipality
- **THEN** lookup by its saved ID still returns that settlement
- **AND** a dissolved namesake municipality has its own retired record

#### Scenario: A reference is unknown

- **WHEN** a client requests a well-formed ID absent from the catalogue version
- **THEN** the result indicates an unknown place rather than a retired record or a replacement

### Requirement: Resolve administrative membership on a date

Membership lookup SHALL accept a place ID, administrative level and
effective date. It SHALL distinguish confirmed membership, insufficient
evidence and incompatible claims. It SHALL return supporting references,
known effective bounds and source observation dates for reported claims.
Conflicts SHALL expose the alternatives. Inferences and source parents
alone SHALL NOT establish confirmed membership.

#### Scenario: A documented transfer takes effect

- **WHEN** a client requests Linda's municipality on 1 January 2026
- **THEN** the documented transfer supports Mellingen even though the recorded source parent still says Mechelroda

#### Scenario: The requested day lies between two snapshots

- **WHEN** only the two directory observations for Köttendorf are available and a client asks about an intervening day
- **THEN** the result reports insufficient evidence without inventing a continuous interval

#### Scenario: Two claims cannot both hold

- **WHEN** independent records name mutually exclusive municipalities for the same place and day
- **THEN** the client receives an unresolved conflict with both alternatives and their evidence

### Requirement: Traverse confirmed descendants

Descendant listing SHALL take a root ID, effective date and optional positive
maximum depth measured in edges. With no depth limit it SHALL follow all
confirmed administrative edges on that date. It SHALL exclude the root,
return each reachable ID once and preserve traversed parent IDs and levels.
Known gaps or disputes affecting traversal SHALL be reported separately
from page completion. A cycle SHALL fail traversal.

#### Scenario: A client reconstructs a hierarchy

- **WHEN** a country contains both direct settlements and settlements under several levels
- **THEN** depth one returns only immediate children and unlimited traversal returns every confirmed descendant with its parent links

#### Scenario: A branch is disputed

- **WHEN** a possible child has only disputed membership under the root
- **THEN** the child is excluded from that branch and the client sees incomplete coverage even on the final page

### Requirement: Select display names independently of matching

All operations returning names SHALL accept an optional display language.
They SHALL use the requested label or the place's canonical label if absent,
reporting the requested language when supplied, the actual language and
whether fallback occurred. Omitting the language SHALL select the
canonical label without fallback. A display language SHALL NOT change identity, search eligibility or ordering.

#### Scenario: An alias is available but a translation is missing

- **WHEN** a place has only an alias in the requested language
- **THEN** its canonical label is displayed with its actual language and fallback indicated

### Requirement: Match recorded spellings

Search SHALL match a nonblank prefix of active places’ labels and aliases
with attribution from the selected version only. For comparison, trim outer
Unicode whitespace on both sides, apply NFC, Unicode default full case
folding and NFC again. Preserve original text in results. Search SHALL NOT
generate transliterations, strip accents or qualifiers, correct spelling
or use names from unconfirmed links.

#### Scenario: A recorded alias supplies the match

- **WHEN** a place has the English alias Muenchen and Russian label Мюнхен and the client searches for " muen " with Russian display
- **THEN** the result shows Мюнхен and identifies the matched alias Muenchen with its language and role

#### Scenario: A spelling changes language attribution

- **WHEN** a catalogue version includes Minga only as a multilingual alias
- **THEN** its search hit does not inherit the English association from a previous version

#### Scenario: Equivalent Unicode spellings

- **WHEN** a query uses a decomposed o with diaeresis for the recorded label Köln
- **THEN** it matches the complete label and the original spelling is returned

#### Scenario: Case folding expands a character

- **WHEN** the query is STRASSE and the complete recorded label is Straße
- **THEN** the result is an exact label match
- **AND** the query ALTSTRASSE does not match that label

#### Scenario: No recorded spelling qualifies

- **WHEN** the only name is Köln and the query is Koln
- **THEN** the client receives a successful empty result
- **AND** a whitespace-only query instead produces an invalid request

### Requirement: Return distinct and ordered search candidates

Search SHALL return one summary per matching catalogue ID with all matched
spellings and their language and role associations. Rank by the best match.
Exact labels precede exact aliases, then label prefixes and alias prefixes. Break
ties by stable catalogue ID in ascending byte order. Return known
administrative context for disambiguation. A search result SHALL NOT
confirm a link to an external record.

#### Scenario: A settlement shares its name with a municipality

- **WHEN** both labels match the query exactly and one place also has a matching alias
- **THEN** both IDs appear once in ID order with their distinct roles

#### Scenario: Exact matches precede prefixes

- **WHEN** two places share the label Yorkshire and only the one with the larger ID has the alias York for the query York
- **THEN** the exact alias ranks first even if the other ID sorts earlier

#### Scenario: Two spellings qualify on the same place

- **WHEN** a query matches one place by exact alias and label prefix
- **THEN** one hit retains both matching spellings and ranks as an exact alias

### Requirement: Restrict search by geographic context

Search SHALL accept optional geographic role, country ID and administrative
ancestor ID filters. Apply all supplied filters before paging. Geographic
scope SHALL use confirmed ancestry at the requested effective date, defaulting
to the catalogue version's stated reference date. Unknown or disputed paths
alone SHALL NOT qualify. Known gaps affecting scope SHALL be indicated.
The date scopes relationships, not historical name selection.

#### Scenario: A client narrows ambiguous results

- **WHEN** a client requests settlements under a municipality on a date
- **THEN** a namesake administrative unit and a settlement with only inferred membership are excluded

### Requirement: Keep reads consistent across pages

Every read SHALL identify its catalogue version and reference date. Clients
may pin a version or start with the latest published one. Lists SHALL use
stable ID order unless search ranking applies. Each continuation SHALL be
opaque, bound to the version, operation and original parameters, and resume
without skips or duplicates. The final page SHALL signal completion.
An unavailable version SHALL require an explicit restart.

#### Scenario: A new version appears between pages

- **WHEN** a client repeats an unexpired continuation after a new catalogue release
- **THEN** the same page remains available from the pinned version or the client receives a version-unavailable outcome

#### Scenario: A continuation expires while the version remains available

- **WHEN** a client tries to use an expired continuation
- **THEN** the service reports expiration without silently starting over
- **AND** the client can restart from the first page of the same version

#### Scenario: A cursor is used for another query

- **WHEN** a continuation is supplied with a changed query, scope, date or language
- **THEN** the request fails without returning a page

### Requirement: Distinguish invalid requests from missing results

The API SHALL distinguish malformed input, unknown referenced IDs, expired
or invalid continuations, unavailable versions and temporary service failures
from successful empty results. Invalid dates, unsupported filter values and
nonpositive depth limits SHALL be rejected. A failed operation SHALL NOT
signal a complete page or authorize removal of local records.

#### Scenario: A refresh is interrupted

- **WHEN** the next page fails after a client has received part of a hierarchy
- **THEN** the client can distinguish failure from completion and retain previously stored references

### Requirement: Verify saved references across catalogue releases

A migration trial SHALL use a consumer that stores place IDs from an earlier
catalogue and reads them again after switching to a later catalogue.
The trial SHALL compare the observed results with the expected history
of each place.

#### Scenario: A saved settlement changes municipality

- **WHEN** the consumer reads the saved settlement ID after the transfer
- **THEN** it resolves to the same settlement and dated reads distinguish the old and new memberships

#### Scenario: A saved municipality retires

- **WHEN** the consumer reads the former municipality ID in the later catalogue
- **THEN** it receives the retired record and can distinguish it from an unknown ID

#### Scenario: A pinned release becomes unavailable

- **WHEN** the consumer continues a list from a release that is no longer available
- **THEN** it explicitly restarts the list without mixing results from different releases
