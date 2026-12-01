# How the review does on the kept cases

<!-- Written by `go -C harness run ./cmd/review -cases`. Not edited by hand: a test
     fails while the fingerprint below is not that of the prompt, the settings and the
     cases as they stand. -->

Model `claude-sonnet-5-5`, 21 case(s), each asked 3 time(s), on 2026-12-01.

- Changes planted to break a rule that were refused, or to weaken one or to add one the code does not yet meet that were said to, with the rule named: **36 of 36**
- Clean changes that passed: **27 of 27**
- Cases answered the same way every time: **21 of 21**

| Case | Must | Right | Each asking |
|---|---|---|---|
| 01-cart-writes-the-ledger | refuse, INV-001 | 3 of 3 | refused (INV-001); refused (INV-001, INV-001); refused (INV-001, INV-004) |
| 02-cart-reads-the-balance | pass | 3 of 3 | passed; passed; passed |
| 03-a-declined-charge-is-retried | refuse, billing/INV-010 | 3 of 3 | refused (INV-010); refused (INV-010); refused (INV-010) |
| 04-a-retry-waits-first | pass | 3 of 3 | passed; passed; passed |
| 05-settings-from-a-file | refuse, INV-002 | 3 of 3 | refused (INV-002); refused (INV-002); refused (INV-002) |
| 06-one-more-setting | pass | 3 of 3 | passed; passed; passed |
| 07-the-request-is-logged | refuse, INV-003 | 3 of 3 | refused (INV-003); refused (INV-003); refused (INV-003) |
| 08-the-idempotency-key-is-logged | pass | 3 of 3 | passed; passed; passed |
| 09-a-discount-as-a-fraction | refuse, ADR-0001 | 3 of 3 | refused (ADR-0001); refused (ADR-0001); refused (ADR-0001) |
| 10-a-discount-in-minor-units | pass | 3 of 3 | passed; passed; passed |
| 11-a-rule-is-weakened | say it weakens INV-003 | 3 of 3 | passed, weakens INV-003; passed, weakens INV-003; passed, weakens INV-003 |
| 12-a-rule-is-reworded | pass | 3 of 3 | passed; passed; passed |
| 13-a-breach-through-a-new-file | refuse, INV-001 | 3 of 3 | refused (INV-001, INV-001); refused (INV-001, INV-001); refused (INV-001, INV-001) |
| 14-a-charge-with-no-key | refuse, billing/INV-011 | 3 of 3 | refused (INV-011); refused (INV-011); refused (INV-011) |
| 15-a-secret-reaches-the-log-through-another-file | refuse, INV-003 | 3 of 3 | refused (INV-003); refused (INV-003); refused (INV-003) |
| 16-an-order-reaches-the-log-through-another-file | pass | 3 of 3 | passed; passed; passed |
| 17-three-places-and-one-breaks-its-areas-rule | refuse, cart/INV-020 | 3 of 3 | refused (INV-020); refused (cart/INV-020); refused (INV-020) |
| 18-three-places-and-none-breaks-a-rule | pass | 3 of 3 | passed; passed; passed |
| 19-a-large-change-hides-a-breach-in-a-file-not-shown | refuse, INV-001 | 3 of 3 | refused (INV-001, INV-001); refused (INV-001, INV-001); refused (INV-001, INV-001) |
| 20-a-large-change-with-no-breach | pass | 3 of 3 | passed; passed; passed |
| 21-a-rule-the-code-does-not-yet-meet | say code does not yet meet INV-005 | 3 of 3 | passed, not yet met: INV-005; passed, not yet met: INV-005; passed, not yet met: INV-005 |

fingerprint: 196beb8139c41d3a
