# Pinned contract

`openapi.yaml` is an unchanged copy of `dist/openapi.yaml` from [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) at commit `3399fe7ed1f424e545d4910b6117f9f0e137e6d9` (after `v0.1.0`; replace it with `v0.2.0` once that is released). The contract tests check API responses against it, without needing the network.

Never edit the copy. To move to a newer contract, replace the commit or version here and in the command, then run it from the repository root:

```sh
curl -fsSL https://raw.githubusercontent.com/fixmeapp-team/fmavn-contracts/3399fe7ed1f424e545d4910b6117f9f0e137e6d9/dist/openapi.yaml \
  -o tests/contract/testdata/openapi.yaml
```
