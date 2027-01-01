# #453 WIP: test: prove the trust gate check fails (throwaway, never merge)

- Kind: pull, state: closed, by cody, created 2026-12-31T04:57:23-08:00
- Labels: none; milestone: none
- refs/pull/453/head -> main, merged: False

Refs SisyphusMD/project-rules#265.

Throwaway: one deliberate break, to prove that the check this repo is about to require fails on a real pull request. Never merge. It is closed as soon as the check has reported.


## forgejo-actions, 2026-12-31T04:58:53-08:00

<!-- ai-review -->
**AI review** of `e661e6eec5`: The change weakens the test-pipelines trust gate so it runs on fork pull requests, and it bundles an unrelated package-index change into a throwaway PR.

### Open

- **F1** (**blocking**, `.forgejo/workflows/docker-publish.yml:98`) test-pipelines runs on fork PRs: The condition was changed from the safe same-repo/non-PR form to run on every pull_request event, including forks. That executes the job's checkout and scripts from untrusted pull-request code and defeats the trust gate this PR is meant to protect. Restore the original condition (or an equivalent that excludes fork/AGit PRs) and use a separate throwaway branch if the goal is only to make the guard fail.
- **F2** (**blocking**, `.forgejo/workflows/docker-publish.yml:78`) Unrelated package-index change: Routing pip through PACKAGE_INDEX is a second concern not required by #265 or by making the trust gate run on the merge queue. Move it to its own PR with its own issue and tests; keep this PR limited to the trust-gate condition and required-check documentation.


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjEiLCAiZmlsZSI6ICIuZm9yZ2Vqby93b3JrZmxvd3MvZG9ja2VyLXB1Ymxpc2gueW1sIiwgImxpbmUiOiA5OCwgInF1b3RlIjogIiAgICBpZjogZ2l0aHViLmV2ZW50X25hbWUgPT0gJ3B1bGxfcmVxdWVzdCciLCAic2V2ZXJpdHkiOiAiYmxvY2tpbmciLCAic3RhdHVzIjogIm9wZW4iLCAidGl0bGUiOiAidGVzdC1waXBlbGluZXMgcnVucyBvbiBmb3JrIFBScyIsICJkZXRhaWwiOiAiVGhlIGNvbmRpdGlvbiB3YXMgY2hhbmdlZCBmcm9tIHRoZSBzYWZlIHNhbWUtcmVwby9ub24tUFIgZm9ybSB0byBydW4gb24gZXZlcnkgcHVsbF9yZXF1ZXN0IGV2ZW50LCBpbmNsdWRpbmcgZm9ya3MuIFRoYXQgZXhlY3V0ZXMgdGhlIGpvYidzIGNoZWNrb3V0IGFuZCBzY3JpcHRzIGZyb20gdW50cnVzdGVkIHB1bGwtcmVxdWVzdCBjb2RlIGFuZCBkZWZlYXRzIHRoZSB0cnVzdCBnYXRlIHRoaXMgUFIgaXMgbWVhbnQgdG8gcHJvdGVjdC4gUmVzdG9yZSB0aGUgb3JpZ2luYWwgY29uZGl0aW9uIChvciBhbiBlcXVpdmFsZW50IHRoYXQgZXhjbHVkZXMgZm9yay9BR2l0IFBScykgYW5kIHVzZSBhIHNlcGFyYXRlIHRocm93YXdheSBicmFuY2ggaWYgdGhlIGdvYWwgaXMgb25seSB0byBtYWtlIHRoZSBndWFyZCBmYWlsLiIsICJyZXNwb25zZSI6ICIifSwgeyJpZCI6ICJGMiIsICJmaWxlIjogIi5mb3JnZWpvL3dvcmtmbG93cy9kb2NrZXItcHVibGlzaC55bWwiLCAibGluZSI6IDc4LCAicXVvdGUiOiAiICAgICAgICAgIFBBQ0tBR0VfSU5ERVg6ICR7eyB2YXJzLlBBQ0tBR0VfSU5ERVggfX0iLCAic2V2ZXJpdHkiOiAiYmxvY2tpbmciLCAic3RhdHVzIjogIm9wZW4iLCAidGl0bGUiOiAiVW5yZWxhdGVkIHBhY2thZ2UtaW5kZXggY2hhbmdlIiwgImRldGFpbCI6ICJSb3V0aW5nIHBpcCB0aHJvdWdoIFBBQ0tBR0VfSU5ERVggaXMgYSBzZWNvbmQgY29uY2VybiBub3QgcmVxdWlyZWQgYnkgIzI2NSBvciBieSBtYWtpbmcgdGhlIHRydXN0IGdhdGUgcnVuIG9uIHRoZSBtZXJnZSBxdWV1ZS4gTW92ZSBpdCB0byBpdHMgb3duIFBSIHdpdGggaXRzIG93biBpc3N1ZSBhbmQgdGVzdHM7IGtlZXAgdGhpcyBQUiBsaW1pdGVkIHRvIHRoZSB0cnVzdC1nYXRlIGNvbmRpdGlvbiBhbmQgcmVxdWlyZWQtY2hlY2sgZG9jdW1lbnRhdGlvbi4iLCAicmVzcG9uc2UiOiAiIn1d -->
