# Pinned contract

`openapi.yaml` is an unchanged copy of `dist/openapi.yaml` from [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) at commit `36e95b2c9f4c20ba2397127ee8aeac50c2e1346d` (after `v0.1.0`; replace it with `v0.2.0` once that is released). The contract tests check API responses against it, without needing the network.

Never edit the copy. To move to a newer contract, replace the commit or version here and in the command, then run it from the repository root:

```sh
curl -fsSL https://raw.githubusercontent.com/fixmeapp-team/fmavn-contracts/36e95b2c9f4c20ba2397127ee8aeac50c2e1346d/dist/openapi.yaml \
  -o tests/contract/testdata/openapi.yaml
```
