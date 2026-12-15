# #403 chore(deps): update aquasec/trivy docker tag to v0.77.0

- Kind: pull, state: open, by renovate, created 2026-12-01T03:02:16-08:00
- Labels: none; milestone: none
- renovate/aquasec-trivy-0.x -> main, merged: False

This PR contains the following updates:

| Package | Update | Change |
|---|---|---|
| [aquasec/trivy](https://www.aquasec.com/products/trivy/) ([source](https://github.com/aquasecurity/trivy)) | minor | `0.76.2` → `0.77.0` |

---

### Release Notes

<details>
<summary>aquasecurity/trivy (aquasec/trivy)</summary>

### [`v0.77.0`](https://github.com/aquasecurity/trivy/blob/HEAD/CHANGELOG.md#0770-2026-12-01)

[Compare Source](https://github.com/aquasecurity/trivy/compare/v0.76.2...v0.77.0)

##### Features

- **crypto:** add built-in checks of cryptographic assets ([#&#8203;11394](https://github.com/aquasecurity/trivy/issues/11394)) ([78479c9](https://github.com/aquasecurity/trivy/commit/78479c92dd00b4a80bbcf1e2a27752aab09526fd))
- **crypto:** add check for small EC private keys ([#&#8203;11479](https://github.com/aquasecurity/trivy/issues/11479)) ([e2c05f7](https://github.com/aquasecurity/trivy/commit/e2c05f7ae66bedacd4a51594a71cbe95566cc838))
- **crypto:** describe keys that crypto/x509 cannot parse ([#&#8203;11404](https://github.com/aquasecurity/trivy/issues/11404)) ([53d77b9](https://github.com/aquasecurity/trivy/commit/53d77b9ee282913284dcfa6621f0a5cc9ce4e6c7))
- **crypto:** read certificates from JKS keystores ([#&#8203;11400](https://github.com/aquasecurity/trivy/issues/11400)) ([559ee38](https://github.com/aquasecurity/trivy/commit/559ee386546eab9dd829dd96ff5afd5c46164750))
- **crypto:** read unencrypted certificates from PKCS[#&#8203;12](https://github.com/aquasecurity/trivy/issues/12) keystores ([#&#8203;11399](https://github.com/aquasecurity/trivy/issues/11399)) ([2f4aaf7](https://github.com/aquasecurity/trivy/commit/2f4aaf7e7caa9eb91fb6abefc05a78a899698b5b))
- **crypto:** report private keys from PKCS[#&#8203;12](https://github.com/aquasecurity/trivy/issues/12) and JKS keystores ([#&#8203;11524](https://github.com/aquasecurity/trivy/issues/11524)) ([d8890ee](https://github.com/aquasecurity/trivy/commit/d8890eeda024bdda22c91a3cdc3cedd089327113))
- **crypto:** report the EC-P-192 algorithm for P-192 keys and certificates ([#&#8203;11431](https://github.com/aquasecurity/trivy/issues/11431)) ([6ec0da2](https://github.com/aquasecurity/trivy/commit/6ec0da294ff6501226a42a222a313938e79d95e0))
- **crypto:** show findings in table output ([#&#8203;11395](https://github.com/aquasecurity/trivy/issues/11395)) ([4cdb2db](https://github.com/aquasecurity/trivy/commit/4cdb2db63d52cfb5f6c9199e2d08196f2bb9dc77))
- **crypto:** suppress findings via ignore files ([#&#8203;11413](https://github.com/aquasecurity/trivy/issues/11413)) ([0bd8831](https://github.com/aquasecurity/trivy/commit/0bd8831e5d74eeea62ee9f11a95ba35f79b0cb49))
- **echo:** support Echo Go package scanning ([#&#8203;11438](https://github.com/aquasecurity/trivy/issues/11438)) ([0e40f81](https://github.com/aquasecurity/trivy/commit/0e40f8178a375c68aeca146e4dc4e89ff1009587))
- **echo:** support Echo NuGet package scanning ([#&#8203;11456](https://github.com/aquasecurity/trivy/issues/11456)) ([c22582a](https://github.com/aquasecurity/trivy/commit/c22582a1a226379b070041a9e76dcd615c343328))
- **go:** collect h1 checksums of Go modules as package digests ([#&#8203;11547](https://github.com/aquasecurity/trivy/issues/11547)) ([b12cc96](https://github.com/aquasecurity/trivy/commit/b12cc9634756eb6e425c24c05e568473e4cf608e))
- **java:** include all 429 rate-limited URLs in POM resolution error ([#&#8203;11527](https://github.com/aquasecurity/trivy/issues/11527)) ([c8885e9](https://github.com/aquasecurity/trivy/commit/c8885e9575576c059dee6bf6c47092f560697d89))
- **java:** warn once per repository on rejected maven credentials ([#&#8203;11530](https://github.com/aquasecurity/trivy/issues/11530)) ([e9f7876](https://github.com/aquasecurity/trivy/commit/e9f78769e9c3fceeb54f5649cfe8be5e45ccc00d))
- **server:** add Custom field to secret findings ([#&#8203;11672](https://github.com/aquasecurity/trivy/issues/11672)) ([82aee5e](https://github.com/aquasecurity/trivy/commit/82aee5ed037a4a4bf68e08396e37709bf52d7647))
- support multiple package digests with acquisition sources ([#&#8203;11216](https://github.com/aquasecurity/trivy/issues/11216)) ([d18962e](https://github.com/aquasecurity/trivy/commit/d18962e8f8177361e8397924f6aa6838c4a351aa))
- **ubuntu:** support Ubuntu 26.10 ([#&#8203;11460](https://github.com/aquasecurity/trivy/issues/11460)) ([201dda0](https://github.com/aquasecurity/trivy/commit/201dda06333414b44147f9b4a867d46d30590084))

##### Bug Fixes

- **alpine:** preserve dependencies with fuzzy version requirements ([#&#8203;11384](https://github.com/aquasecurity/trivy/issues/11384)) ([5ad7d8e](https://github.com/aquasecurity/trivy/commit/5ad7d8e15bd209b2732a65d2beb032a94a391983))
- **arm:** decode base64 VM custom data ([#&#8203;11668](https://github.com/aquasecurity/trivy/issues/11668)) ([938cb66](https://github.com/aquasecurity/trivy/commit/938cb6655b058e8eb4718d8e9123ee62368a806a))
- **arm:** find blob containers and map their public access values ([#&#8203;11662](https://github.com/aquasecurity/trivy/issues/11662)) ([c566097](https://github.com/aquasecurity/trivy/commit/c566097154228835c15bb9faf94c5d89f2c4fafc))
- **arm:** give missing resource fields the resource location ([#&#8203;11698](https://github.com/aquasecurity/trivy/issues/11698)) ([4feb155](https://github.com/aquasecurity/trivy/commit/4feb155fdd7d76803d31032113ed6ce2088267ee))
- **arm:** read Key Vault network ACL default action from resource properties ([#&#8203;11424](https://github.com/aquasecurity/trivy/issues/11424)) ([d811e7b](https://github.com/aquasecurity/trivy/commit/d811e7b34f163067e787a7cb5810e9bd25867ad7))
- **arm:** read NSG rules from the securityRules property and child resources ([#&#8203;11663](https://github.com/aquasecurity/trivy/issues/11663)) ([f320e69](https://github.com/aquasecurity/trivy/commit/f320e6920b687db2072e34baed9aab75152f84ef))
- **cloudformation:** handle malformed Fn::Select and Fn::FindInMap ([#&#8203;11711](https://github.com/aquasecurity/trivy/issues/11711)) ([a7b0d64](https://github.com/aquasecurity/trivy/commit/a7b0d649ea07bf957acdb7a742edc81d27358f2c))
- **cloudformation:** read SqsManagedSseEnabled for SQS queues ([#&#8203;11722](https://github.com/aquasecurity/trivy/issues/11722)) ([c14584a](https://github.com/aquasecurity/trivy/commit/c14584a6c49d9cf4cf62d54281437bf2d97864d6))
- **cloudformation:** resolve short form of !Condition ([#&#8203;11432](https://github.com/aquasecurity/trivy/issues/11432)) ([99878c0](https://github.com/aquasecurity/trivy/commit/99878c0026131a2e7cbf83d11abd8ec5b64ddbde))
- **cloudformation:** set the file context on condition map entries ([#&#8203;11429](https://github.com/aquasecurity/trivy/issues/11429)) ([a2a80d4](https://github.com/aquasecurity/trivy/commit/a2a80d42401106b9d16de2e7f89c1df7a9824c90))
- **containerd:** export image by its stored name ([#&#8203;11511](https://github.com/aquasecurity/trivy/issues/11511)) ([60b6903](https://github.com/aquasecurity/trivy/commit/60b69032794eb8003b64cb3267dfa10270736b5b))
- fail on read errors in .trivyignore ([#&#8203;11414](https://github.com/aquasecurity/trivy/issues/11414)) ([25c07ab](https://github.com/aquasecurity/trivy/commit/25c07ab70ce6a73244a70af0c7bf2762e318a830))
- **flag:** load built-in compliance spec from --cache-dir ([#&#8203;11675](https://github.com/aquasecurity/trivy/issues/11675)) ([13e05e7](https://github.com/aquasecurity/trivy/commit/13e05e7469dfe913488dcc06fabb28ea72c94880))
- **go:** parse `-X` ldflags values without CSV splitting ([#&#8203;11727](https://github.com/aquasecurity/trivy/issues/11727)) ([87ab02c](https://github.com/aquasecurity/trivy/commit/87ab02caa3bc338e70cf07285774b5ca3fdb2b4e))
- **image:** export by full image ID with the containerd image store ([#&#8203;11665](https://github.com/aquasecurity/trivy/issues/11665)) ([92f029f](https://github.com/aquasecurity/trivy/commit/92f029f9f591b9a9b4696dce96c7a2ce19672b80))
- **image:** use ACR audience for Azure registry tokens ([#&#8203;11598](https://github.com/aquasecurity/trivy/issues/11598)) ([38b8e97](https://github.com/aquasecurity/trivy/commit/38b8e97fe386e949a10db94d56cd15786be68491))
- **java:** check repository policy before skipping a shared Maven mirror ([#&#8203;11613](https://github.com/aquasecurity/trivy/issues/11613)) ([edf9f5c](https://github.com/aquasecurity/trivy/commit/edf9f5c13d27ba1f6b1bc747f2f41a383dc56dc9))
- **java:** resolve repositories from pom.xml, parent POMs and imported BOMs as Maven does ([#&#8203;11437](https://github.com/aquasecurity/trivy/issues/11437)) ([3fd6cca](https://github.com/aquasecurity/trivy/commit/3fd6cca8d34cf40ad969e59ddf890d070f22ffd6))
- **java:** warn on invalid remote POM/metadata ([#&#8203;11609](https://github.com/aquasecurity/trivy/issues/11609)) ([0bec99e](https://github.com/aquasecurity/trivy/commit/0bec99e09cad358e4ea77b0dab9d3e112e40130f))
- **k8s:** accept tolerations without a value ([#&#8203;11425](https://github.com/aquasecurity/trivy/issues/11425)) ([914b658](https://github.com/aquasecurity/trivy/commit/914b658c88d6413bea4a6233082a0abd6f4a9c8c))
- **license:** categorize MIT-0 as unencumbered ([#&#8203;11498](https://github.com/aquasecurity/trivy/issues/11498)) ([4918c34](https://github.com/aquasecurity/trivy/commit/4918c342b06b49892d6d4db43f1446f9b25be272))
- **misconf:** adapt logging option of Ansible s3_bucket module ([#&#8203;11624](https://github.com/aquasecurity/trivy/issues/11624)) ([8e97bd4](https://github.com/aquasecurity/trivy/commit/8e97bd43024ff0110e46c3589878caa0fcca9000))
- **misconf:** apply checks with subtypes only to matching inputs ([#&#8203;11501](https://github.com/aquasecurity/trivy/issues/11501)) ([decb934](https://github.com/aquasecurity/trivy/commit/decb934aa98f55ec351e8986c06bd2f84b254630))
- **misconf:** keep all API Gateway v1 stages, resources and root methods ([#&#8203;11408](https://github.com/aquasecurity/trivy/issues/11408)) ([40d866c](https://github.com/aquasecurity/trivy/commit/40d866c4b10122cc022f07968aa918d0645e9536))
- **misconf:** use TLS_1_2 as the default security policy for API Gateway domain names ([#&#8203;11124](https://github.com/aquasecurity/trivy/issues/11124)) ([239be7b](https://github.com/aquasecurity/trivy/commit/239be7b2671a3c9706bbfec2ba4677210cbdcdec))
- **nodejs:** add dependency edges for Bun workspaces ([#&#8203;11650](https://github.com/aquasecurity/trivy/issues/11650)) ([93f5509](https://github.com/aquasecurity/trivy/commit/93f550934528871ec678ee9e2ccaef1a29b96c7b))
- **nodejs:** derive Bun package name and version from the identifier ([#&#8203;11071](https://github.com/aquasecurity/trivy/issues/11071)) ([5c3eac0](https://github.com/aquasecurity/trivy/commit/5c3eac0c163c0a31ac4e6316da04dcc8a48db7b8))
- **nodejs:** match npm link targets on a path boundary ([#&#8203;11495](https://github.com/aquasecurity/trivy/issues/11495)) ([93e461b](https://github.com/aquasecurity/trivy/commit/93e461b7b74f2c970dca9b1af2c3a4735a9da060))
- **nodejs:** read yarn.lock block fields by indent level ([#&#8203;11496](https://github.com/aquasecurity/trivy/issues/11496)) ([a2a154d](https://github.com/aquasecurity/trivy/commit/a2a154d75f577508ff4b5f1312bc0f621806e428))
- **oracle:** add Oracle Linux 10 EOL date ([#&#8203;11601](https://github.com/aquasecurity/trivy/issues/11601)) ([6cd398d](https://github.com/aquasecurity/trivy/commit/6cd398d59b7f9e3bed6d6f11670dc79f3b443245))
- **rocky:** add Rocky Linux 10 EOL date ([#&#8203;11531](https://github.com/aquasecurity/trivy/issues/11531)) ([c5b87b7](https://github.com/aquasecurity/trivy/commit/c5b87b773ef61e266c31ca39b314172733e48889))
- **rust:** retain direct dependencies declared without version ([#&#8203;11248](https://github.com/aquasecurity/trivy/issues/11248)) ([482bbeb](https://github.com/aquasecurity/trivy/commit/482bbeb9fd84054d30ba33be96eaf63105f31270))
- **sbom:** preserve third-party repository class in SBOM ([#&#8203;11466](https://github.com/aquasecurity/trivy/issues/11466)) ([ca86fa8](https://github.com/aquasecurity/trivy/commit/ca86fa87e27be910dc488f035522b0fff91f3166))
- **secret:** find AWS access key IDs followed by punctuation ([#&#8203;11602](https://github.com/aquasecurity/trivy/issues/11602)) ([00b7394](https://github.com/aquasecurity/trivy/commit/00b73947fd14332e6648b0b38edbb1ca5380a222))
- **server:** use the correct flag name in the --custom-headers warning ([#&#8203;11673](https://github.com/aquasecurity/trivy/issues/11673)) ([a3f27af](https://github.com/aquasecurity/trivy/commit/a3f27af92c07b90fa527d18e3145563433100c44))
- **swift:** trim a trailing slash from a Package.resolved location ([#&#8203;11580](https://github.com/aquasecurity/trivy/issues/11580)) ([3c5c874](https://github.com/aquasecurity/trivy/commit/3c5c8746a4157e7b2d1a83024abdfb7bd6dd2ccc))
- **terraform:** convert primitives to string in list attributes ([#&#8203;11223](https://github.com/aquasecurity/trivy/issues/11223)) ([0231990](https://github.com/aquasecurity/trivy/commit/0231990f702f626e6981afaafcb0c97d43be28c7))
- **terraform:** parse TF_VAR\_ values for variables of complex types as HCL ([#&#8203;11701](https://github.com/aquasecurity/trivy/issues/11701)) ([f94c2ef](https://github.com/aquasecurity/trivy/commit/f94c2ef22036ec1d3f2a85d34ce686b75a82ea41))

##### Performance Improvements

- **vex:** open each VEX repository document once per repository set ([#&#8203;11477](https://github.com/aquasecurity/trivy/issues/11477)) ([273e46e](https://github.com/aquasecurity/trivy/commit/273e46ebb8f55fee0ae9c1d912bef1ab0bfd1b7b))

</details>

---

### Configuration

📅 **Schedule**: (UTC)

- Branch creation
  - At any time (no schedule defined)
- Automerge
  - At any time (no schedule defined)

🚦 **Automerge**: Disabled by config. Please merge this manually once you are satisfied.

♻ **Rebasing**: Whenever PR is behind base branch, or you tick the rebase/retry checkbox.

🔕 **Ignore**: Close this PR and you won't be reminded about this update again.

---

 - [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box

---

Refs #349: standing issue for dependency updates.
<!--renovate-debug:eyJjcmVhdGVkSW5WZXIiOiI0NS4zLjIiLCJ1cGRhdGVkSW5WZXIiOiI0NS4zLjIiLCJ0YXJnZXRCcmFuY2giOiJtYWluIiwibGFiZWxzIjpbImRvY2tlciIsIm1pbm9yLXVwZGF0ZSJdfQ==-->


## forgejo-actions, 2026-12-01T03:02:29-08:00

<!-- ai-review -->
**AI review** of `71fea68282`: Straightforward Renovate minor-version bump of aquasec/trivy (0.76.2 → 0.77.0) in the two workflow files that pin it by digest. The change is minimal, consistent across both files, references the standing dependency-update issue #349, and introduces no application-code changes that would require new tests.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
