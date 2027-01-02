# Engine extraction stage 0012 — package-owned tests

Date: 2027-01-02

## Changes

- Added CSS package tests for defensive initial-value copies, inherited-property classification, computed-style normalization, and defensive map ownership.
- Added Font package tests for SFNT directory parsing, overlapping table rejection, VORG defaults/overrides, and record ordering.
- Consolidated these tests into one file per package to avoid test-file proliferation.
- Documented why the large existing root suites are currently integration suites rather than movable package unit tests.

## Root test inventory

- CSS browser-facing suites include stylesheet loading, HTML selector matching, form pseudo-state behavior, media/layout interactions, and root-private helpers.
- Font browser-facing suites include FontContainer, SFNTShaper, variable-font, composite-outline, and raster integration.
- These tests must move alongside their corresponding implementation/API boundaries. They are not safe to relocate by changing only their package declaration.

## Validation

Run `go test ./css ./font` and root regression tests locally. No CI result is used as validation.
