# Changelog

## [v3.5.10](https://github.com/k0kubun/pp/tree/v3.5.10)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.9...v3.5.10)

**Merged pull requests:**

- Format complex64 values at their original precision [\#134](https://github.com/k0kubun/pp/pull/134) ([MumuTW](https://github.com/MumuTW))
- Use reflect.Value.IsZero to omit negative zero fields [\#133](https://github.com/k0kubun/pp/pull/133) ([yyyyt-png](https://github.com/yyyyt-png))
- Render colored scalars without a child tab writer [\#132](https://github.com/k0kubun/pp/pull/132) ([CoolCoder54323](https://github.com/CoolCoder54323))

## [v3.5.9](https://github.com/k0kubun/pp/tree/v3.5.9) (2026-12-31)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.8...v3.5.9)

**Merged pull requests:**

- fix: report the caller position with WithLineInfo [\#130](https://github.com/k0kubun/pp/pull/130) ([kamalbuilds](https://github.com/kamalbuilds))
- Print nil funcs as \(type\)\(nil\) [\#131](https://github.com/k0kubun/pp/pull/131) ([kamalbuilds](https://github.com/kamalbuilds))

## [v3.5.8](https://github.com/k0kubun/pp/tree/v3.5.8) (2026-12-31)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.7...v3.5.8)

**Merged pull requests:**

- Sort array and struct map keys by their contents [\#129](https://github.com/k0kubun/pp/pull/129) ([baimocn](https://github.com/baimocn))
- fix: print the offset of times without a zone name [\#128](https://github.com/k0kubun/pp/pull/128) ([conorbronsdon](https://github.com/conorbronsdon))

## [v3.5.7](https://github.com/k0kubun/pp/tree/v3.5.7) (2026-12-30)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.6...v3.5.7)

**Merged pull requests:**

- fix: print shared non-cyclic references in full at each occurrence [\#127](https://github.com/k0kubun/pp/pull/127) ([baimocn](https://github.com/baimocn))
- Print nil maps as type\(nil\) [\#126](https://github.com/k0kubun/pp/pull/126) ([jusbenny0](https://github.com/jusbenny0))
- fix: keep the slice prefix when printing slices of arrays [\#125](https://github.com/k0kubun/pp/pull/125) ([thekuddlekoala](https://github.com/thekuddlekoala))

## [v3.5.6](https://github.com/k0kubun/pp/tree/v3.5.6) (2026-12-23)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.5...v3.5.6)

**Merged pull requests:**

- fix: distinguish overlapping references in pretty printing [\#124](https://github.com/k0kubun/pp/pull/124) ([JohnAdib](https://github.com/JohnAdib))

## [v3.5.5](https://github.com/k0kubun/pp/tree/v3.5.5) (2026-12-16)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.4...v3.5.5)

**Merged pull requests:**

- fix: preserve indexed format arguments with line info [\#123](https://github.com/k0kubun/pp/pull/123) ([JohnAdib](https://github.com/JohnAdib))
- Bump golang.org/x/text from 0.43.0 to 0.44.0 [\#122](https://github.com/k0kubun/pp/pull/122) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump github.com/mattn/go-colorable from 0.1.15 to 0.1.16 [\#121](https://github.com/k0kubun/pp/pull/121) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.42.0 to 0.43.0 [\#120](https://github.com/k0kubun/pp/pull/120) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.5.4](https://github.com/k0kubun/pp/tree/v3.5.4) (2026-10-21)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.3...v3.5.4)

**Merged pull requests:**

- Preserve values for map keys containing NaN [\#119](https://github.com/k0kubun/pp/pull/119) ([yuefdev](https://github.com/yuefdev))

## [v3.5.3](https://github.com/k0kubun/pp/tree/v3.5.3) (2026-10-09)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.2...v3.5.3)

**Merged pull requests:**

- Format Errorf arguments only once [\#118](https://github.com/k0kubun/pp/pull/118) ([abo3losh1](https://github.com/abo3losh1))
- Bump golang.org/x/text from 0.41.0 to 0.42.0 [\#117](https://github.com/k0kubun/pp/pull/117) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.40.0 to 0.41.0 [\#116](https://github.com/k0kubun/pp/pull/116) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.38.0 to 0.40.0 [\#115](https://github.com/k0kubun/pp/pull/115) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.5.2](https://github.com/k0kubun/pp/tree/v3.5.2) (2026-07-15)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.1...v3.5.2)

**Merged pull requests:**

- Reduce allocations in nested rendering [\#114](https://github.com/k0kubun/pp/pull/114) ([apstndb](https://github.com/apstndb))
- Bump golang.org/x/text from 0.37.0 to 0.38.0 [\#113](https://github.com/k0kubun/pp/pull/113) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump github.com/mattn/go-colorable from 0.1.14 to 0.1.15 [\#112](https://github.com/k0kubun/pp/pull/112) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.36.0 to 0.37.0 [\#111](https://github.com/k0kubun/pp/pull/111) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.35.0 to 0.36.0 [\#110](https://github.com/k0kubun/pp/pull/110) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.34.0 to 0.35.0 [\#109](https://github.com/k0kubun/pp/pull/109) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.33.0 to 0.34.0 [\#108](https://github.com/k0kubun/pp/pull/108) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.32.0 to 0.33.0 [\#107](https://github.com/k0kubun/pp/pull/107) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.5.1](https://github.com/k0kubun/pp/tree/v3.5.1) (2026-01-23)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.5.0...v3.5.1)

**Merged pull requests:**

- FIX: 1. fix format when withLineInfo=true; 2. add .gitignore [\#106](https://github.com/k0kubun/pp/pull/106) ([kuchaguangjie](https://github.com/kuchaguangjie))
- Bump golang.org/x/text from 0.31.0 to 0.32.0 [\#105](https://github.com/k0kubun/pp/pull/105) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.30.0 to 0.31.0 [\#104](https://github.com/k0kubun/pp/pull/104) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.29.0 to 0.30.0 [\#103](https://github.com/k0kubun/pp/pull/103) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.28.0 to 0.29.0 [\#102](https://github.com/k0kubun/pp/pull/102) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.27.0 to 0.28.0 [\#101](https://github.com/k0kubun/pp/pull/101) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.26.0 to 0.27.0 [\#100](https://github.com/k0kubun/pp/pull/100) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.5.0](https://github.com/k0kubun/pp/tree/v3.5.0) (2025-07-09)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.4.1...v3.5.0)

**Merged pull requests:**

- Bump golang.org/x/text from 0.24.0 to 0.26.0 [\#99](https://github.com/k0kubun/pp/pull/99) ([dependabot[bot]](https://github.com/apps/dependabot))
- Add SetMaxDepth\(\) method to PrettyPrinter. [\#97](https://github.com/k0kubun/pp/pull/97) ([schmidtw](https://github.com/schmidtw))
- Bump golang.org/x/text from 0.22.0 to 0.24.0 [\#96](https://github.com/k0kubun/pp/pull/96) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.21.0 to 0.22.0 [\#94](https://github.com/k0kubun/pp/pull/94) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump github.com/mattn/go-colorable from 0.1.13 to 0.1.14 [\#93](https://github.com/k0kubun/pp/pull/93) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.20.0 to 0.21.0 [\#92](https://github.com/k0kubun/pp/pull/92) ([dependabot[bot]](https://github.com/apps/dependabot))
- Bump golang.org/x/text from 0.19.0 to 0.20.0 [\#91](https://github.com/k0kubun/pp/pull/91) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.4.1](https://github.com/k0kubun/pp/tree/v3.4.1) (2024-11-27)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.4.0...v3.4.1)

**Merged pull requests:**

- Fix omitEmpty is not propagated [\#90](https://github.com/k0kubun/pp/pull/90) ([apstndb](https://github.com/apstndb))

## [v3.4.0](https://github.com/k0kubun/pp/tree/v3.4.0) (2024-11-27)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.3.0...v3.4.0)

**Merged pull requests:**

- Implement SetOmitEmpty\(\) [\#89](https://github.com/k0kubun/pp/pull/89) ([apstndb](https://github.com/apstndb))
- Bump golang.org/x/text from 0.8.0 to 0.19.0 [\#88](https://github.com/k0kubun/pp/pull/88) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.3.0](https://github.com/k0kubun/pp/tree/v3.3.0) (2024-10-25)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.2.0...v3.3.0)

**Merged pull requests:**

- Bump golang.org/x/text from 0.3.7 to 0.8.0 [\#82](https://github.com/k0kubun/pp/pull/82) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.2.0](https://github.com/k0kubun/pp/tree/v3.2.0) (2022-10-16)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.1.0...v3.2.0)

**Merged pull requests:**

- Expose defaultPrettyPrinter as pp.Default [\#75](https://github.com/k0kubun/pp/pull/75) ([k0kubun](https://github.com/k0kubun))
- Bump github.com/mattn/go-colorable from 0.1.12 to 0.1.13 [\#73](https://github.com/k0kubun/pp/pull/73) ([dependabot[bot]](https://github.com/apps/dependabot))
- doc: fix pp.go arguments word typo [\#68](https://github.com/k0kubun/pp/pull/68) ([rasecoiac03](https://github.com/rasecoiac03))

## [v3.1.0](https://github.com/k0kubun/pp/tree/v3.1.0) (2022-01-06)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.10...v3.1.0)

**Merged pull requests:**

- Use SetDecimalUnit\(true\) by default [\#65](https://github.com/k0kubun/pp/pull/65) ([k0kubun](https://github.com/k0kubun))

## [v3.0.10](https://github.com/k0kubun/pp/tree/v3.0.10) (2022-01-06)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.9...v3.0.10)

**Merged pull requests:**

- Remove k0kubun/colorstring from dependencies [\#64](https://github.com/k0kubun/pp/pull/64) ([k0kubun](https://github.com/k0kubun))

## [v3.0.9](https://github.com/k0kubun/pp/tree/v3.0.9) (2022-01-06)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.8...v3.0.9)

**Merged pull requests:**

- Bump github.com/mattn/go-colorable from 0.1.7 to 0.1.12 [\#63](https://github.com/k0kubun/pp/pull/63) ([dependabot[bot]](https://github.com/apps/dependabot))

## [v3.0.8](https://github.com/k0kubun/pp/tree/v3.0.8) (2021-11-30)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.7...v3.0.8)

**Merged pull requests:**

- build: upgrade `go` directive in `go.mod` to 1.17 [\#62](https://github.com/k0kubun/pp/pull/62) ([Juneezee](https://github.com/Juneezee))
- SetThousandsSeparator [\#61](https://github.com/k0kubun/pp/pull/61) ([mariusgrigoriu](https://github.com/mariusgrigoriu))
- Add ExportedOnly option [\#60](https://github.com/k0kubun/pp/pull/60) ([k0kubun](https://github.com/k0kubun))
- Add SetDecimalUint option [\#55](https://github.com/k0kubun/pp/pull/55) ([k0kubun](https://github.com/k0kubun))
- Add Badge for pkg.go.dev [\#51](https://github.com/k0kubun/pp/pull/51) ([zakuro9715](https://github.com/zakuro9715))
- Fix typo in README.md [\#50](https://github.com/k0kubun/pp/pull/50) ([bl-ue](https://github.com/bl-ue))
- Add Struct Tag Support for Printing [\#49](https://github.com/k0kubun/pp/pull/49) ([rickbau5](https://github.com/rickbau5))
- Ensure time.Time is from standard library [\#48](https://github.com/k0kubun/pp/pull/48) ([bquenin](https://github.com/bquenin))

## [v3.0.7](https://github.com/k0kubun/pp/tree/v3.0.7) (2020-11-18)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.6...v3.0.7)

**Merged pull requests:**

- Resurrect Go 1.11 support [\#46](https://github.com/k0kubun/pp/pull/46) ([k0kubun](https://github.com/k0kubun))

## [v3.0.6](https://github.com/k0kubun/pp/tree/v3.0.6) (2020-11-14)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.5...v3.0.6)

**Merged pull requests:**

- Sort keys of maps [\#45](https://github.com/k0kubun/pp/pull/45) ([k0kubun](https://github.com/k0kubun))

## [v3.0.5](https://github.com/k0kubun/pp/tree/v3.0.5) (2020-11-14)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.4...v3.0.5)

## [v3.0.4](https://github.com/k0kubun/pp/tree/v3.0.4) (2020-11-12)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.3...v3.0.4)

**Merged pull requests:**

- chore: optimize CI [\#44](https://github.com/k0kubun/pp/pull/44) ([deliangyang](https://github.com/deliangyang))
- refactor: use defer release lock [\#43](https://github.com/k0kubun/pp/pull/43) ([deliangyang](https://github.com/deliangyang))

## [v3.0.3](https://github.com/k0kubun/pp/tree/v3.0.3) (2020-08-11)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.2...v3.0.3)

## [v3.0.2](https://github.com/k0kubun/pp/tree/v3.0.2) (2020-05-05)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.1...v3.0.2)

**Merged pull requests:**

- Allow changing coloringEnabled per pp instance [\#37](https://github.com/k0kubun/pp/pull/37) ([k0kubun](https://github.com/k0kubun))
- support Go modules [\#35](https://github.com/k0kubun/pp/pull/35) ([itchyny](https://github.com/itchyny))
- Add max depth var [\#34](https://github.com/k0kubun/pp/pull/34) ([sumerc](https://github.com/sumerc))
- Allow own instances of pp [\#33](https://github.com/k0kubun/pp/pull/33) ([Eun](https://github.com/Eun))
- fix typo of foreground [\#32](https://github.com/k0kubun/pp/pull/32) ([shogo82148](https://github.com/shogo82148))

## [v3.0.1](https://github.com/k0kubun/pp/tree/v3.0.1) (2019-04-02)

[Full Changelog](https://github.com/k0kubun/pp/compare/v3.0.0...v3.0.1)

## [v3.0.0](https://github.com/k0kubun/pp/tree/v3.0.0) (2019-03-04)

[Full Changelog](https://github.com/k0kubun/pp/compare/v2.4.0...v3.0.0)

## [v2.4.0](https://github.com/k0kubun/pp/tree/v2.4.0) (2019-03-03)

[Full Changelog](https://github.com/k0kubun/pp/compare/v2.3.0...v2.4.0)

**Merged pull requests:**

- Fix newline of map type [\#29](https://github.com/k0kubun/pp/pull/29) ([itchyny](https://github.com/itchyny))
- add MIT license file [\#28](https://github.com/k0kubun/pp/pull/28) ([alteholz](https://github.com/alteholz))
- Update the map printer to properly print maps. [\#25](https://github.com/k0kubun/pp/pull/25) ([denniszl](https://github.com/denniszl))

## [v2.3.0](https://github.com/k0kubun/pp/tree/v2.3.0) (2017-01-23)

[Full Changelog](https://github.com/k0kubun/pp/compare/v2.2.0...v2.3.0)

**Merged pull requests:**

- Add WithLineInfo method for print filename and line number along [\#24](https://github.com/k0kubun/pp/pull/24) ([huydx](https://github.com/huydx))

## [v2.2.0](https://github.com/k0kubun/pp/tree/v2.2.0) (2015-07-23)

[Full Changelog](https://github.com/k0kubun/pp/compare/v2.1.0...v2.2.0)

**Merged pull requests:**

- check whether reflect.Value can call `Interface()` [\#19](https://github.com/k0kubun/pp/pull/19) ([skatsuta](https://github.com/skatsuta))
- Fix indent for slices [\#18](https://github.com/k0kubun/pp/pull/18) ([sdidyk](https://github.com/sdidyk))

## [v2.1.0](https://github.com/k0kubun/pp/tree/v2.1.0) (2015-04-25)

[Full Changelog](https://github.com/k0kubun/pp/compare/v2.0.1...v2.1.0)

**Merged pull requests:**

- Custom colors [\#17](https://github.com/k0kubun/pp/pull/17) ([sdidyk](https://github.com/sdidyk))
- Some changes of printer [\#16](https://github.com/k0kubun/pp/pull/16) ([sdidyk](https://github.com/sdidyk))
- Suppress panic caused by Float values [\#15](https://github.com/k0kubun/pp/pull/15) ([yudai](https://github.com/yudai))

## [v2.0.1](https://github.com/k0kubun/pp/tree/v2.0.1) (2015-03-01)

[Full Changelog](https://github.com/k0kubun/pp/compare/v2.0.0...v2.0.1)

**Merged pull requests:**

- escape sequences to pipe [\#13](https://github.com/k0kubun/pp/pull/13) ([mattn](https://github.com/mattn))

## [v2.0.0](https://github.com/k0kubun/pp/tree/v2.0.0) (2015-02-14)

[Full Changelog](https://github.com/k0kubun/pp/compare/v1.3.0...v2.0.0)

**Merged pull requests:**

- Fold a large buffer [\#12](https://github.com/k0kubun/pp/pull/12) ([k0kubun](https://github.com/k0kubun))

## [v1.3.0](https://github.com/k0kubun/pp/tree/v1.3.0) (2015-02-14)

[Full Changelog](https://github.com/k0kubun/pp/compare/v1.2.0...v1.3.0)

**Merged pull requests:**

- Implement time.Time pretty printer [\#11](https://github.com/k0kubun/pp/pull/11) ([k0kubun](https://github.com/k0kubun))

## [v1.2.0](https://github.com/k0kubun/pp/tree/v1.2.0) (2015-02-14)

[Full Changelog](https://github.com/k0kubun/pp/compare/v1.1.0...v1.2.0)

**Merged pull requests:**

- Color escaped characters inside strings [\#10](https://github.com/k0kubun/pp/pull/10) ([motemen](https://github.com/motemen))

## [v1.1.0](https://github.com/k0kubun/pp/tree/v1.1.0) (2015-02-14)

[Full Changelog](https://github.com/k0kubun/pp/compare/v1.0.0...v1.1.0)

**Merged pull requests:**

- Handle circular structures [\#9](https://github.com/k0kubun/pp/pull/9) ([motemen](https://github.com/motemen))

## [v1.0.0](https://github.com/k0kubun/pp/tree/v1.0.0) (2015-01-09)

[Full Changelog](https://github.com/k0kubun/pp/compare/v0.0.1...v1.0.0)

**Merged pull requests:**

- remove unused struct. [\#7](https://github.com/k0kubun/pp/pull/7) ([walf443](https://github.com/walf443))
- customizable Print\* functions output [\#6](https://github.com/k0kubun/pp/pull/6) ([walf443](https://github.com/walf443))

## [v0.0.1](https://github.com/k0kubun/pp/tree/v0.0.1) (2014-12-29)

[Full Changelog](https://github.com/k0kubun/pp/compare/71948a64abfb9f3877ee472dba16472ca6d8e773...v0.0.1)

**Merged pull requests:**

- fix: `Fprintln` infinite loop bug. [\#3](https://github.com/k0kubun/pp/pull/3) ([kyokomi](https://github.com/kyokomi))
- Support windows [\#1](https://github.com/k0kubun/pp/pull/1) ([k0kubun](https://github.com/k0kubun))



\* *This Changelog was automatically generated by [github_changelog_generator](https://github.com/github-changelog-generator/github-changelog-generator)*
