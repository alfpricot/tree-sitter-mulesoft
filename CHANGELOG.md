# Changelog

## 1.1.0 (2026-12-17)

### Features

* add Python and Go bindings for both grammars (#61)

### Bug Fixes

* **release:** publish each PyPI project from its own environment (#63)
* **ci:** drop matrix expressions from job names (#59)
* declare Node 24 or later and bring the docs in line (#58)

## 1.0.2 (2026-12-08)

### Bug Fixes

* **deps:** accept any cc 1.x release from 1.10 on (#54) (#53)

## 1.0.1 (2026-11-24)

### Bug Fixes

* **dataweave:** accept a key-value pair as an if branch in an object (#47) (#46)

## 1.0.0 (2026-11-14)

### Breaking Changes

* **dataweave:** require commas in object types, tighten attribute selectors, apply generic types (#44)
* **dataweave:** add type annotations, selectors and patterns (#42)
* **dataweave:** require separators and fix operator precedence (#41)

## 0.1.2 (2026-10-29)

### Bug Fixes

* **dataweave:** stop reading division in arrays as a regex (#33)
