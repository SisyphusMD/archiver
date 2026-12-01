# #401 fix(deps): update module github.com/aptible/supercronic to v0.2.52

- Kind: pull, state: closed, by renovate, created 2026-11-30T11:02:26-08:00
- Labels: none; milestone: none
- refs/pull/401/head -> main, merged: True

This PR contains the following updates:

| Package | Change | [Age](https://docs.renovatebot.com/merge-confidence/) | [Confidence](https://docs.renovatebot.com/merge-confidence/) |
|---|---|---|---|
| [github.com/aptible/supercronic](https://github.com/aptible/supercronic) | `v0.2.51` → `v0.2.52` | ![age](https://developer.mend.io/api/mc/badges/age/go/github.com%2faptible%2fsupercronic/v0.2.52?slim=true) | ![confidence](https://developer.mend.io/api/mc/badges/confidence/go/github.com%2faptible%2fsupercronic/v0.2.51/v0.2.52?slim=true) |

---

### Release Notes

<details>
<summary>aptible/supercronic (github.com/aptible/supercronic)</summary>

### [`v0.2.52`](https://github.com/aptible/supercronic/releases/tag/v0.2.52)

[Compare Source](https://github.com/aptible/supercronic/compare/v0.2.51...v0.2.52)

#### What's Changed

- Various package and Go version updates, also some much needed GHA cleanup by [@&#8203;almathew](https://github.com/almathew) in [#&#8203;253](https://github.com/aptible/supercronic/pull/253)
- Remove redundant login that no longer works by [@&#8203;almathew](https://github.com/almathew) in [#&#8203;254](https://github.com/aptible/supercronic/pull/254)

**Full Changelog**: <https://github.com/aptible/supercronic/compare/v0.2.51...v0.2.52>

### Installation Instructions

#### supercronic-linux-amd64

Add the following stanza to your Dockerfile to install `supercronic-linux-amd64`.

You will need to install `curl` beforehand.

```

# Latest releases available at https://github.com/aptible/supercronic/releases
ENV SUPERCRONIC_URL=https://github.com/aptible/supercronic/releases/download/v0.2.52/supercronic-linux-amd64 \
    SUPERCRONIC_SHA1SUM=ceb24d8f00dd413eae87e7ff0b3b10d065acbf98 \
    SUPERCRONIC=supercronic-linux-amd64

RUN curl -fsSLO "$SUPERCRONIC_URL" \
 && echo "${SUPERCRONIC_SHA1SUM}  ${SUPERCRONIC}" | sha1sum -c - \
 && chmod +x "$SUPERCRONIC" \
 && mv "$SUPERCRONIC" "/usr/local/bin/${SUPERCRONIC}" \
 && ln -s "/usr/local/bin/${SUPERCRONIC}" /usr/local/bin/supercronic
```

#### supercronic-linux-386

Add the following stanza to your Dockerfile to install `supercronic-linux-386`.

You will need to install `curl` beforehand.

```

# Latest releases available at https://github.com/aptible/supercronic/releases
ENV SUPERCRONIC_URL=https://github.com/aptible/supercronic/releases/download/v0.2.52/supercronic-linux-386 \
    SUPERCRONIC_SHA1SUM=de32e482fbe292ccf372f47300636747e8457fbe \
    SUPERCRONIC=supercronic-linux-386

RUN curl -fsSLO "$SUPERCRONIC_URL" \
 && echo "${SUPERCRONIC_SHA1SUM}  ${SUPERCRONIC}" | sha1sum -c - \
 && chmod +x "$SUPERCRONIC" \
 && mv "$SUPERCRONIC" "/usr/local/bin/${SUPERCRONIC}" \
 && ln -s "/usr/local/bin/${SUPERCRONIC}" /usr/local/bin/supercronic
```

#### supercronic-linux-arm

Add the following stanza to your Dockerfile to install `supercronic-linux-arm`.

You will need to install `curl` beforehand.

```

# Latest releases available at https://github.com/aptible/supercronic/releases
ENV SUPERCRONIC_URL=https://github.com/aptible/supercronic/releases/download/v0.2.52/supercronic-linux-arm \
    SUPERCRONIC_SHA1SUM=00ec0cc62c338c1252ef734cdd1515998f39e0a9 \
    SUPERCRONIC=supercronic-linux-arm

RUN curl -fsSLO "$SUPERCRONIC_URL" \
 && echo "${SUPERCRONIC_SHA1SUM}  ${SUPERCRONIC}" | sha1sum -c - \
 && chmod +x "$SUPERCRONIC" \
 && mv "$SUPERCRONIC" "/usr/local/bin/${SUPERCRONIC}" \
 && ln -s "/usr/local/bin/${SUPERCRONIC}" /usr/local/bin/supercronic
```

#### supercronic-linux-arm64

Add the following stanza to your Dockerfile to install `supercronic-linux-arm64`.

You will need to install `curl` beforehand.

```

# Latest releases available at https://github.com/aptible/supercronic/releases
ENV SUPERCRONIC_URL=https://github.com/aptible/supercronic/releases/download/v0.2.52/supercronic-linux-arm64 \
    SUPERCRONIC_SHA1SUM=142ec4bf0bbea1aef833ff03a2e720734d3e6d3f \
    SUPERCRONIC=supercronic-linux-arm64

RUN curl -fsSLO "$SUPERCRONIC_URL" \
 && echo "${SUPERCRONIC_SHA1SUM}  ${SUPERCRONIC}" | sha1sum -c - \
 && chmod +x "$SUPERCRONIC" \
 && mv "$SUPERCRONIC" "/usr/local/bin/${SUPERCRONIC}" \
 && ln -s "/usr/local/bin/${SUPERCRONIC}" /usr/local/bin/supercronic
```

</details>

---

### Configuration

📅 **Schedule**: (UTC)

- Branch creation
  - At any time (no schedule defined)
- Automerge
  - At any time (no schedule defined)

🚦 **Automerge**: Enabled.

♻ **Rebasing**: Whenever PR is behind base branch, or you tick the rebase/retry checkbox.

🔕 **Ignore**: Close this PR and you won't be reminded about this update again.

---

 - [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box

---

Refs #349: standing issue for dependency updates.
<!--renovate-debug:eyJjcmVhdGVkSW5WZXIiOiI0NS4zLjIiLCJ1cGRhdGVkSW5WZXIiOiI0NS4zLjIiLCJ0YXJnZXRCcmFuY2giOiJtYWluIiwibGFiZWxzIjpbInBhdGNoLXVwZGF0ZSJdfQ==-->


## renovate, 2026-11-30T11:02:27-08:00

### ℹ️ Artifact update notice

##### File name: go.mod

In order to perform the update(s) described in the table above, Renovate ran the `go get` command, which resulted in the following additional change(s):


- The `go` directive was updated for compatibility reasons


Details:


| **Package** | **Change**           |
| :---------- | :------------------- |
| `go`        | `1.27.3` -> `1.27.4` |

## forgejo-actions, 2026-11-30T11:02:44-08:00

<!-- ai-review -->
**AI review** of `1224605068`: Routine Renovate dependency bump of supercronic v0.2.51→v0.2.52 with the expected go-directive side-effect from `go get`. Diff is minimal, correctly scoped to issue #349, and no new behaviour requires new tests.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
