## Catalogue switch

Use a test-only HTTP fixture dated 2025-06-01 for the earlier release.
It models the district directory and the March name observations described
in the settlement-comparison and localized-names evidence under openspec/specs/. It is not a published
release. Switch the same consumer to the demonstration handler serving
de-demo-1 (2026-12-03). Each endpoint serves one version at a time.

Store the IDs returned by the first release. Keep labels and membership
observations separate from identity. Re-read the original IDs after the
switch and compare with these expectations.

| Saved ID | Earlier release | Later release |
| --- | --- | --- |
| p009 | Linda, settlement in p005 | Same settlement in p004 |
| p005 | Mechelroda, active municipality | Retired municipality with successor p004 |
| p006 | Mechelroda, settlement | Still a distinct settlement |
| p004 | Mellingen, active municipality | Same active municipality |

Check both sides of the transfer in the later release. The parent of p009
is p005 on 2025-12-31 and p004 on 2026-01-01. Use an unknown ID as a
negative control. Test a label change separately with fictional data,
since the observations do not establish a rename for these places.

Keep partial list results, version and cursor together. On a version
failure discard all three, start a fresh list and pin its version for
every continuation. Compare the completed list with a clean read.
