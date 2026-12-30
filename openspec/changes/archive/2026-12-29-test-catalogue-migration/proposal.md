## Why

Applications can store a place ID today, but the demonstration API serves
only one catalogue version. A consumer needs to know what happens to a
saved reference when it switches to a newer release.

## What Changes

- Design a migration trial using two dated catalogue versions and a consumer
  that has already stored place IDs.
- Compare reads before and after the switch, including renamed places,
  retired municipalities and membership changes.
- Test how the consumer resumes a paginated read when its version is no
  longer available.

## Impact

The trial will exercise the [catalogue API](../../../specs/catalogue-api/spec.md)
and [place identity](https://github.com/haspadar/matilda-geo/blob/d7884cadd18bf700b45ac875a06f8a57da1e4066/openspec/specs/place-identity/spec.md) contracts.
Provider selection and production storage remain open.
