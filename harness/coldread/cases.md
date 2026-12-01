# How the cold read does on the kept cases

<!-- Written by `go -C harness run ./cmd/coldread -cases`. Not edited by hand: a test
     fails while the fingerprint below is not that of the prompt, the settings and the
     cases as they stand. -->

Model `claude-sonnet-5-5`, 10 case(s), each asked 3 time(s), on 2026-12-01.

- Designs made unclear that were failed: **18 of 18**
- Clear designs that passed: **12 of 12**
- Cases answered the same way every time: **10 of 10**

| Case | Must | Right | Each asking |
|---|---|---|---|
| 01-a-clear-design | pass | 3 of 3 | passed; passed; passed |
| 02-two-parts-disagree | fail | 3 of 3 | failed; failed; failed |
| 03-insides-left-to-the-code | pass | 3 of 3 | passed; passed; passed |
| 04-a-part-is-never-described | fail | 3 of 3 | failed; failed; failed |
| 05-a-gap-owned-up-to | pass | 3 of 3 | passed; passed; passed |
| 06-how-it-works-says-nothing | fail | 3 of 3 | failed; failed; failed |
| 07-a-part-has-no-files | fail | 3 of 3 | failed; failed; failed |
| 08-a-decision-added-whole | pass | 3 of 3 | passed; passed; passed |
| 09-a-decision-leans-on-what-is-not-here | fail | 3 of 3 | failed; failed; failed |
| 10-what-it-is-for-is-elsewhere | fail | 3 of 3 | failed; failed; failed |

fingerprint: 7e8259bfbe1ab6bd
