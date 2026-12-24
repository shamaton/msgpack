# Changelog

## [v3.3.1](https://github.com/shamaton/msgpack/compare/v3.3.0...v3.3.1) - 2026-12-22

- fix: prevent panics when decoding str/bin into non-byte slices and decoding truncated values ([GHSA-4c9r-hc5q-wwfq](https://github.com/shamaton/msgpack/security/advisories/GHSA-4c9r-hc5q-wwfq)) by @Uditdp0406
- build(deps): bump securego/gosec from 244f1f6f4d1d0d14f89e79a73dab1219eabb5228 to 69fbb8caa186ff4bf9b96fe4c9f580aef2bffa5e by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/169

## [v3.3.0](https://github.com/shamaton/msgpack/compare/v3.2.8...v3.3.0) - 2026-11-27

- fix: decode unregistered ext types into ext.Raw instead of erroring (#124) by @shamaton in https://github.com/shamaton/msgpack/pull/138
- build(deps): bump actions/setup-go from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/164
- build(deps): bump github/codeql-action/upload-sarif from 3ea37a44b6e4e6847c46edae209410d258d548d1 to 38112626f97ac1fd7acf3df7ebca51f4677c1b38 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/165

## [v3.2.8](https://github.com/shamaton/msgpack/compare/v3.2.7...v3.2.8) - 2026-11-17

- build(deps): bump securego/gosec from 14c713478ed40c9bdfa56d35d9c2142b91608106 to 244f1f6f4d1d0d14f89e79a73dab1219eabb5228 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/160
- build(deps): bump github/codeql-action/upload-sarif from 0911ee96d2d6c8def97122c36c5cadd93829a4b4 to 3ea37a44b6e4e6847c46edae209410d258d548d1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/161

## [v3.2.7](https://github.com/shamaton/msgpack/compare/v3.2.6...v3.2.7) - 2026-11-08

- fix: handle interface destinations holding pointers or requiring methods by @shamaton in https://github.com/shamaton/msgpack/pull/152
- build(deps): bump Songmu/tagpr from 1.21.3 to 1.22.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/154
- build(deps): bump securego/gosec from 707f2271f66579a18e1da25794b1e8012247274b to 14c713478ed40c9bdfa56d35d9c2142b91608106 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/155
- build(deps): bump github/codeql-action/upload-sarif from 7c1e4cf0b20d7c1872b26569c00ba908797a59bf to 0911ee96d2d6c8def97122c36c5cadd93829a4b4 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/156

## [v3.2.6](https://github.com/shamaton/msgpack/compare/v3.2.5...v3.2.6) - 2026-10-25

- fix(stream): avoid EOF when decoding ext into pointer/interface destinations by @shamaton in https://github.com/shamaton/msgpack/pull/148
- build(deps): bump Songmu/tagpr from 1.21.2 to 1.21.3 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/147

## [v3.2.5](https://github.com/shamaton/msgpack/compare/v3.2.4...v3.2.5) - 2026-10-20

- build(deps): bump securego/gosec from 7b1b5cebe007d62fb58eacb90fc571112939ec30 to 707f2271f66579a18e1da25794b1e8012247274b by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/142
- fix: validate 32-bit declared lengths in the buffer decoder by @shamaton in https://github.com/shamaton/msgpack/pull/143

## [v3.2.4](https://github.com/shamaton/msgpack/compare/v3.2.3...v3.2.4) - 2026-10-15

- build(deps): bump securego/gosec from 8075fd2e520d33330afe168f26fc7a91f57f2cbc to 681347199262bc33b9b5119ae2b448dec5718240 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/126
- build(deps): bump codecov/codecov-action from 7.0.0 to 7.1.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/125
- build(deps): bump reviewdog/action-golangci-lint from 2.10.0 to 2.10.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/132
- build(deps): bump securego/gosec from 681347199262bc33b9b5119ae2b448dec5718240 to 65c2c082857febe898116edeb1fcddea0193634a by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/131
- build(deps): bump Songmu/tagpr from 1.20.3 to 1.21.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/130
- build(deps): bump actions/download-artifact from 8.0.1 to 8.0.2 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/133
- build(deps): bump securego/gosec from 65c2c082857febe898116edeb1fcddea0193634a to 7b1b5cebe007d62fb58eacb90fc571112939ec30 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/134
- build(deps): bump Songmu/tagpr from 1.21.1 to 1.21.2 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/135
- build(deps): bump reviewdog/action-golangci-lint from 2.10.1 to 2.10.2 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/136
- fix: prevent decoder crashes on unhashable map keys and deep nesting by @shamaton in https://github.com/shamaton/msgpack/pull/139
- build(deps): bump actions/upload-artifact from 7.0.1 to 7.0.2 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/137

## [v3.2.3](https://github.com/shamaton/msgpack/compare/v3.2.2...v3.2.3) - 2026-09-13

- fix: Move internal-only time package under internal (#62) by @shamaton in https://github.com/shamaton/msgpack/pull/121
- build(deps): bump securego/gosec from 598d6146b91b2370c6f11f7d3cb256119d8cbfc4 to 8075fd2e520d33330afe168f26fc7a91f57f2cbc by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/122

## [v3.2.2](https://github.com/shamaton/msgpack/compare/v3.2.1...v3.2.2) - 2026-09-06

- fix: honor registered ext coders for named non-struct types across encode/decode and stream APIs (#55) by @shamaton in https://github.com/shamaton/msgpack/pull/117
- build(deps): bump Songmu/tagpr from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/118
- build(deps): bump securego/gosec from 57f161386e11e13e4c8a37255bc1a6502993d079 to 598d6146b91b2370c6f11f7d3cb256119d8cbfc4 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/119

## [v3.2.1](https://github.com/shamaton/msgpack/compare/v3.2.0...v3.2.1) - 2026-08-30

- Bump securego/gosec from 849570622f56a251c015c0e2417aebafc0216e17 to 45b083a0cb42119d61b1e0e364d8c62c68f6f5cd by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/104
- Bump actions/setup-go from 6.5.0 to 7.0.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/100
- Bump Songmu/tagpr from 1.20.0 to 1.20.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/101
- Bump actions/labeler from 6.2.0 to 7.0.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/102
- Bump actions/checkout from 7.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/103
- Bump securego/gosec from 45b083a0cb42119d61b1e0e364d8c62c68f6f5cd to 5e72efc19d97e11549b3427b83fab3257a8c9894 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/107
- Add security policy by @shamaton in https://github.com/shamaton/msgpack/pull/111
- Bump securego/gosec from 5e72efc19d97e11549b3427b83fab3257a8c9894 to 57f161386e11e13e4c8a37255bc1a6502993d079 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/113
- Bump Songmu/tagpr from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/114

## [v3.2.0](https://github.com/shamaton/msgpack/compare/v3.1.2...v3.2.0) - 2026-07-14

- Potential fix for code scanning alert no. 1: Workflow does not contain permissions by @shamaton in https://github.com/shamaton/msgpack/pull/75
- Bump actions/upload-artifact from 5.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/77
- Bump securego/gosec from de65614d10a6b84029e3e1215567b8ce7e490f23 to 6351b0c6fcc7d75acb230a9be7f9047aada322ae by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/78
- Bump actions/download-artifact from 5.0.0 to 8.0.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/79
- ci: update some workflows by @shamaton in https://github.com/shamaton/msgpack/pull/84
- Bump actions/checkout from 6.0.2 to 6.0.3 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/80
- Bump Songmu/tagpr from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/81
- Bump securego/gosec from 6351b0c6fcc7d75acb230a9be7f9047aada322ae to 9addc97cefc9460a114e3c36f536b935da3b98c9 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/85
- chore: update README by @shamaton in https://github.com/shamaton/msgpack/pull/86
- Bump securego/gosec from 9addc97cefc9460a114e3c36f536b935da3b98c9 to f1c81de5fcdf7b466b229fb24ca02d1a8406dd09 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/87
- Bump codecov/codecov-action from 6.0.1 to 7.0.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/88
- Bump securego/gosec from f1c81de5fcdf7b466b229fb24ca02d1a8406dd09 to caf8857bbd3276599d0176b0528e9712bb0b5bec by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/89
- Bump actions/checkout from 6.0.3 to 7.0.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/90
- Bump securego/gosec from caf8857bbd3276599d0176b0528e9712bb0b5bec to 11023e51e1f46c4ea63315bdb7670f073442168f by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/94
- Bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/91
- Bump actions/cache from 5.0.5 to 6.1.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/93
- Bump securego/gosec from 11023e51e1f46c4ea63315bdb7670f073442168f to 849570622f56a251c015c0e2417aebafc0216e17 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/95
- Bump actions/labeler from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/96
- Require Go 1.24 by @shamaton in https://github.com/shamaton/msgpack/pull/97

## [v3.1.2](https://github.com/shamaton/msgpack/compare/v3.1.1...v3.1.2) - 2026-05-19
- chore: clean up and pin GitHub Actions workflows by @shamaton in https://github.com/shamaton/msgpack/pull/71
- Bump codecov/codecov-action from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/shamaton/msgpack/pull/73
- fix: harden numeric conversions for gosec by @shamaton in https://github.com/shamaton/msgpack/pull/74

## [v3.1.1](https://github.com/shamaton/msgpack/compare/v3.1.0...v3.1.1) - 2026-05-12
- chore: isolate formatting cleanup from #60 by @shamaton in https://github.com/shamaton/msgpack/pull/61
- Add tagpr configuration by @shamaton in https://github.com/shamaton/msgpack/pull/63
- fix: validate ext frame bounds before byte-slice decode by @hyp3rd in https://github.com/shamaton/msgpack/pull/60

## [v3.1.0](https://github.com/shamaton/msgpack/commits/v3.1.0) - 2026-02-06
- Add embedded struct support with optimized fast path by @shamaton in https://github.com/shamaton/msgpack/pull/58
