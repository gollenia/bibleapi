# Changelog

## [1.1.0] - 2026-12-20

### Added

- Add `/verse-of-the-day` with a bundled HelloAO dataset, translation selection, optional original-language text and versification mapping.

## [1.0.1] - 2026-12-08

### Added

- Expose translation display metadata at `/translations` and accept the short translation keys from the `info` tables.

### Changed

- Translation databases must contain one `info` row with display metadata; databases without it are skipped.

### Fixed

- Correct the Schlachter 1951 and SBL Greek New Testament license metadata to CC BY 4.0.

## [1.0.0] - 2026-12-08

### Added

- Include Schlachter 1951, Berean Standard Bible, Louis Segond 1910, the SBL Greek New Testament and the Westminster Leningrad Codex.
- Read book metadata directly from each translation's `books` table and cache chapter and verse counts at startup.
- Accept book codes alongside short names in verse references and order numeric chapter and verse ranges correctly.
- Add source and license information for the bundled Bible texts.

### Changed

- Replace the previous `de`, `en` and `fr` databases with the VPL-based translations. Translation keys now match database filenames: `sch_esword`, `bsb_esword`, `fra_esword`, `sbl_esword` and `wlc_esword`.
- Use `sch_esword` as the default translation when present. Book names and IDs come from each database.
- Publish the bundled databases in the multi-platform Docker image.

### Notes

- Verse counts reflect available entries; some translations omit individual verse numbers. WLC contains source markup in a small number of verses.
