# Pinned contract

`openapi.yaml` is an unchanged copy of `dist/openapi.yaml` from [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) at version `v0.1.0`. The contract tests check API responses against it, without needing the network.

Never edit the copy. To move to a newer contract, replace the version here and in the command, then run it from the repository root:

```sh
curl -fsSL https://raw.githubusercontent.com/fixmeapp-team/fmavn-contracts/v0.1.0/dist/openapi.yaml \
  -o tests/contract/testdata/openapi.yaml
```
