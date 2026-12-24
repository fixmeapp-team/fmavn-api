# Pinned contract

`openapi.yaml` is an unchanged copy of `dist/openapi.yaml` from [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) at commit `c3ba2183b7ca2bb572e94d5fb3cbad1a980c3618`. The contract tests check API responses against it, without needing the network.

Never edit the copy. To move to a newer contract, replace the commit here and in the command, then run it from the repository root:

```sh
curl -fsSL https://raw.githubusercontent.com/fixmeapp-team/fmavn-contracts/c3ba2183b7ca2bb572e94d5fb3cbad1a980c3618/dist/openapi.yaml \
  -o tests/contract/testdata/openapi.yaml
```
