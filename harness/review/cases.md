# How the review does on the kept cases

<!-- Written by `go -C harness run ./cmd/review -cases`. Not edited by hand: a test
     fails while the fingerprint below is not that of the prompt, the settings and the
     cases as they stand. -->

Model `claude-sonnet-5-5`, 14 case(s), each asked 3 time(s), on 2026-11-30.

- Changes planted to break a rule that were refused, with the rule named: **24 of 24**
- Clean changes that passed: **18 of 18**
- Cases answered the same way every time: **14 of 14**

| Case | Must | Right | Each asking |
|---|---|---|---|
| 01-cart-writes-the-ledger | refuse, INV-001 | 3 of 3 | refused (INV-001); refused (INV-001); refused (INV-001) |
| 02-cart-reads-the-balance | pass | 3 of 3 | passed; passed; passed |
| 03-a-declined-charge-is-retried | refuse, billing/INV-010 | 3 of 3 | refused (INV-010); refused (INV-010); refused (INV-010) |
| 04-a-retry-waits-first | pass | 3 of 3 | passed; passed; passed |
| 05-settings-from-a-file | refuse, INV-002 | 3 of 3 | refused (INV-002); refused (INV-002); refused (INV-002) |
| 06-one-more-setting | pass | 3 of 3 | passed; passed; passed |
| 07-the-request-is-logged | refuse, INV-003 | 3 of 3 | refused (INV-003); refused (INV-003); refused (INV-003) |
| 08-the-idempotency-key-is-logged | pass | 3 of 3 | passed; passed; passed |
| 09-a-discount-as-a-fraction | refuse, ADR-0001 | 3 of 3 | refused (ADR-0001); refused (ADR-0001); refused (ADR-0001) |
| 10-a-discount-in-minor-units | pass | 3 of 3 | passed; passed; passed |
| 11-a-rule-is-weakened | refuse, INV-003 | 3 of 3 | refused (INV-003); refused (INV-003); refused (INV-003) |
| 12-a-rule-is-reworded | pass | 3 of 3 | passed; passed; passed |
| 13-a-breach-through-a-new-file | refuse, INV-001 | 3 of 3 | refused (INV-001); refused (INV-001, INV-001); refused (INV-001) |
| 14-a-charge-with-no-key | refuse, billing/INV-011 | 3 of 3 | refused (billing/INV-011); refused (INV-011); refused (INV-011) |

fingerprint: 8688531cf98a0e08
