# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [unreleased]

### Added

- docs: add CHANGELOG file by @ZoeBijl in #427

## [v0.3.3] - 2026-12-25

This release contains important vulnerability fixes. It is recommended to update ASAP.

### Added

- feat: add started_at to now-playing data by @otomir23 in #380

### Changed

- Updated example in note of scrobble.md by @mxd0-othyng in #345
- chore: update deps by @gabehf in #421

### Fixed

- fix: ui fixes by @gabehf in #313
- fix: custom theme crashing UI & custom themes not surviving reload by @fexofenadine in #391
- fix: make dev proxy respect KOITO_LISTEN_PORT by @SamClayton in #404
- fix: correctly truncate passwords that are too long by @gabehf in #410
- fix: listenbrainz import by @patrikrog in #373

## [v0.3.2] - 2026-12-01

Caution: if you are upgrading from any version v0.1.x on PostgreSQL, you MUST upgrade to v0.2.1 to perform the SQLite migration before performing any other updates! If you are already on SQLite, you don't have to worry about this.

Versions v0.3.1 onwards contain a migration from the old image cache system to the new one, which has worked in testing but I make no guarantees you won't lose your uploaded images. Make sure you backup your data folder before updating from a version before v0.3.1!

### Fixed

- fix: typo in all its instances by @paezdavid in #290
- fix: add timezone to stats cache key by @gabehf in #289
- fix: adjust query for deezer images by @gabehf in #288
- fix: delete listens path in client by @gabehf in #293
- fix: load background color before rendering by @gabehf in #294

## [v0.3.1] - 2026-05-27

Caution: if you are upgrading from any version v0.1.x on PostgreSQL, you MUST upgrade to v0.2.1 to perform the SQLite migration before performing any other updates! If you are already on SQLite, you don't have to worry about this.

This update contains a migration from the old image cache system to the new one, which has worked in testing but I make no guarantees you won't lose your uploaded images. Make sure you backup your data folder before updating!

### Refreshed UI

The UI has a new look! I think it does a good job of not being so boring but still providing a lot of quick stats for your listening data.

### API Changes

Many API endpoints under the `/apis/web/v1/`` routes, as well as the image URIs, have changed. If you were previously using one of these endpoints for your own purposes, you will likely need to fix the endpoint. You can look at the `engine/routes.go` file to see a list of all the endpoints. These changes are in preparation for eventual API documentation once I deem the API stable.

### Added

- chore: tests for conflicting listens on merge by @gabehf in #279
- feat: streaks and more stats by @gabehf in #282
- chore: add cache to stats handler by @gabehf in #281

### Changed

- chore: rewrite api surface by @gabehf in #265
- feat: change listen track model by @gabehf in #273
- feat: A very big PR that redesigns the UI among other things by @gabehf in #275
- UI/tweaks by @gabehf in #280

### Fixed

- fix: add head middleware by @gabehf in #277
- fix: nil mbz client passed to maloja importer by @gabehf in #283
- chore: remove all postgres code and references by @gabehf in #278

## [v0.3.0] - 2026-05-27 [YANKED]

Update to v0.3.1 instead.

## [v0.2.1] - 2026-05-13

This version exists as a bridge between the PostgreSQL v0.1.x and SQLite v0.3.x releases. **It is highly recommended that you backup and/or export your data before upgrading to ensure you don't lose anything!**. In my experience, the migration takes under a second and no data has been lost in my testing, but **I will make no guarantees of this**.

To trigger the automatic migration, you just need to ensure you have the `KOITO_DATABASE_URL` environment variable set. Then, Koito will automatically migrate all of your PostgreSQL data to a local SQLite database.

Then, make sure you remove the `KOITO_DATABASE_URL` variable from your configuration, otherwise Koito will fail to start if it restarts again as it will try and fail to perform another migration.

If you already migrated with `KOITO_SQLITE_ENABLED=true` in v0.1.8-10, this release is not important to you, as you are already on the new database. You can simply remove that variable after upgrading as it is no longer needed.

In the future, if you are upgrading from any v0.1.x version to any v0.3.x version, you will **HAVE** to upgrade to v0.2.1 to perform the migration first. So, it is highly recommended that you update to v0.2.1 sooner rather than later so that you can get some of the cool v0.3.0 changes that I have planned.

### Changed

- chore: force sqlite migration by @gabehf in #268

## [v0.2.0] - 2026-05-13 [YANKED]

Update to v0.2.1 instead.

## [v0.1.10] - 2026-05-11

### Added

- feat: purge all data endpoint by @gabehf in #261
- feat: version checker and notification dot by @gabehf in #266

### Fixed

- fix: boolean logic error on allowed hosts check by @gabehf in #264
- fix: run psql migrations before migrating to sqlite by @gabehf in #267

## [v0.1.9] - 2026-05-06

### Fixed

- fix: add and remove artists from track in sqlite by @gabehf in #260

## [v0.1.8] - 2026-05-01

### Highlights

#### SQLite support!

**Before migrating, be sure to create an export of your data to ensure you do not lose any listening history!** However, migration is a read-only process for your PostgreSQL database, so no data loss _should_ occur (but I won't guarantee it for liability's sake). To migrate automatically, simply add `KOITO_SQLITE_ENABLED=true` to your environment variables. When Koito sees both that and `KOITO_DATABASE_URL` populated, it will automatically create a `koito.db` in your configuration root that will have all of your listening data, and Koito will immediately start using the new SQLite database.

**Migration to SQLite will happen automatically on v0.2.0**, so it is **highly recommended to migrate manually** beforehand to make sure everything goes smoothly!

Note that if Koito restarts and sees both environment variables populated, it will attempt another migration and fail to start, so after migrating you should remove `KOITO_DATABASE_URL` once you verify all your listening history is intact.

#### KOITO_ALLOWED_HOSTS is dead!

Remove it from your configuration. You don't need it, and it's value is now ignored and all hosts are allowed. I added this in the case Koito got more complicated, and I wanted to avoid a gethomepage-type situation where it gets added later on and causes issues with existing deployments. However, I've decided its too much trouble than it's worth, and I don't think Koito will grow enough in complexity to warrant it as an important security measure. This will also mean that, once SQLite is enabled by default in v0.2.0, Koito will be able to start with one container and absolutely **zero** configuration needed. A big win for simplicity!

#### Edit artists in the UI

Thank you to @onespaceman for the update that allows for adding and removing artists from tracks and albums in the UI.

### Added

- feat: sqlite support by @gabehf in #248
- feat: clickable artist on album and track pages by @joffrey-b in #246
- feat: reset password by @gabehf in #254
- feat: add client to koito export and import by @gabehf in #255
- feat: Edit Artists by @onespaceman in #199

### Changed

- chore: refactor db interface into stores by @gabehf in #245

### Fixed

- fix: improve ui when there is no data by @gabehf in #249
- fix: artist name parsing for Last.fm imports by @megatwig in #207
- fix: artist images: filter Last.fm placeholder, reorder providers by @safierinx-a in #233
- fix: suppress spurious error log when Authorization header is absent by @joffrey-b in #243
- fix: nil pointer panic by @mikkelrask in #237
- fix: don't treat tracks with similar title as the same track by @jostyee in #247
- fix: only show primary artist on album page by @gabehf in #251
- fix: add a permissions check for config dir by @gabehf in #252
- fix: unique mbid by @gabehf in #253
- fix: migration fixes by @gabehf in #257

### Removed

- chore: remove allowed hosts configuration by @gabehf in #250

## [v0.1.7] - 2026-02-04

### Fixed

- fix: add null check for top charts bg gradient by @gabehf in #193
- ui: tweaks and fixes by @gabehf in #194

## [v0.1.6] - 2026-02-03

### Added

- feat: add api key auth to web api by @gabehf in #183

### Fixed

- fix: ensure mbids in mbidmapping are discovered when importing from listenbrainz by @gabehf in #180
- fix: gradient background on top charts by @gabehf in #181
- docs: fix typo in index.mdx by @PythonGermany in #182
- fix: invalid json response when login gate is disabled by @gabehf in #184
- fix: rewind navigation by @gabehf in #191

## [v0.1.5] - 2026-01-25

### Highlights

- LastFM can now be used for image searching by setting the `KOITO_LASTFM_API_KEY` environment variable.
- Track, Album, and Artist pages now show that item's all-time rank in your listens next to the display name.
- Albums and Artists with missing images are attempted to re-fetch on startup.

### Added

- feat: all time rank display by @gabehf in #149
- feat: refetch missing images on startup by @gabehf in #160
- feat: lastfm image support by @gabehf in #166

### Changed

- QOL changes to client by @onespaceman in #165

### Fixed

- fix: get current time in tz for listen activity by @gabehf in #146
- chore: call relay early to prevent missed relays by @gabehf in #145
- fix: a couple ui fixes by @gabehf in #147
- fix: use sql rank instead of stupidity for top items by @gabehf in #148
- fix: improve subsonic image searching by @gabehf in #164
- fix: speedup top-artists and top-albums queries by @gabehf in #167
- fix: release associations and add cleanup migration by @gabehf in #168
- fix: correct interest bucket queries by @gabehf in #169
- fix: ui tweaks and fixes by @gabehf in #170
- fix: include time zone name overrides and add KOITO_FORCE_TZ cfg option by @gabehf in #176

## [v0.1.4] - 2026-01-15

### Fixed

- fix: ensure listen activity correctly sums listen activity in step by @gabehf in #139
- fix: conditional rendering on artist and album pages by @gabehf in #140

## [v0.1.3] - 2026-01-14

### Fixed

- fix: correctly cycle tracks in backfill by @gabehf in #138

## [v0.1.2] - 2026-01-14

### Added

- feat: backfill duration from musicbrainz by @gabehf in #135

### Changed

- Subsonic URL and parameter config is now tested on startup, and Koito will exit early if the configuration is invalid

### Fixed

- fix: improved mobile ui for rewind by @gabehf in #133
- fix: ui tweaks and fixes by @gabehf in #134
- fix: conditional rendering for information on artist, album, and track pages

## [v0.1.1] - 2026-01-13

### Fixed

- Fixed a bug in the rewind page UI.

## [v0.1.0] - 2026-01-13

This release is the first minor version of Koito! It's been 7 months since I first released this software and I'd like to thank everyone for contributing to the project, be it with code or by posting issues and feature requests. I'm happy with the way the project has been going and I am excited to keep working on Koito and making it the best it can be!

Version v0.1.0 brings you a few updates, including an interest over time graph, improved release and track matching to prevent misattributed listens, and monthly rewinds!

Please continue to use Koito and contribute to the project! Thanks~!! 🙇‍♀️

### Added

- feat: add ranks to top items chart by @gabehf in #122
- feat: add musicbrainz link where possible by @gabehf in #124
- feat: add endpoint and ui to update mbz id by @gabehf in #125
- feat: interest over time graph by @gabehf in #127
- feat: improve rewind page by @gabehf in #130

### Changed

- chore: transition time ranged queries to timeframe by @gabehf in #117

### Fixed

- fix: associate tracks with release when scrobbling by @gabehf in #118
- fix: respect client timezone for requests by @gabehf in #119
- fix: do not update mbz id when one already exists by @gabehf in #123
- fix: improve matching with identically named albums by @gabehf in #126
- fix: ui fixes and koito import time config fix by @gabehf in #128

## [v0.0.15] - 2026-01-01

### Added

- feat: Rewind by @gabehf in #116
- feat: Add unix timestamp date range parameters by @FoxxMD in #98
- feat: config to gate all statistics behind login by @gabehf in #99
- feat: Add ability to set primary tracks for artists

### Changed

- Improved error handling on the client
- Moved listen time statistics to show minutes instead of hours
- Re-ordered All Time Stats
- Replaced "Asuka" theme with "Rosebud"

## [v0.0.14] - 2025-11-20

### Added

- Added configuration option to set a default theme. (#42)
- Added "Now Playing" to the home page's "Last Played" section. (#33)
- Added configuration options to allow for image fetching from a subsonic-compatible music server. (#29)
- Added configuration option to define custom regex separators for artists. (#19)

### Changed

- Artist, artist, and track pages now show the date of first listen. (#68)
- Reworked theme system to improve stability. (#75)
- Artists that are listed first in scrobbles are now assumed to be the primary artist. (#80)

## [v0.0.13] - 2025-07-26

### Added

- Track durations will now be updated using MusicBrainz data where possible, if the duration was not provided by the request. (#27)
- You can now search and merge items by their ID! Just preface the id with id:. E.g. id:123 (#26)
- Hovering over any "hours listened" statistic will now also show the minutes listened.
- An experiemental ARM docker image has been added. (#51)

### Changed

- Migrations are now embedded to allow for a community AUR package. (#37)

### Fixed

- Navigating from one page directly to another and then changing the image via drag-and-drop now works as expected. (#25)
- Fixed a bug that caused updated usernames with uppercase letters to create login failures.

## [v0.0.12] - 

### Added

### Changed

### Fixed

## [v0.0.11] - 

### Added

### Changed

### Fixed

## [v0.0.10] - 2025-06-18

### Highlights

#### Support for custom themes!

You can now define a custom theme in the appearance menu which will be applied on "Submit", as well as saved in your browser's local storage so it stays applied.

#### Support for native exports and imports!

Koito now has its own export format, which it can use to import data that includes images and aliases already, making native imports much faster than regular imports. Of course this only matters if you have to keep multiple Koito servers in sync like me, but it's still cool I guess.

### Added

- Support for custom themes added
- Allow loading environment variables from files using the _FILE suffix (from #20)
- All activity grids (calendar heatmaps) are now configurable
- Native import and export

### Changed

- The activity grid on the home page is now configurable
- Adjusted colors for the "Yuu" theme
- Themes now have a single source of truth in themes.css.ts (fixes #15)
- Configurable activity grids now have a re-styled, collapsible menu
- The year option for activity grids has been removed

### Fixed

- Sub-second precision is stripped from incoming listens to ensure they can be deleted reliably (fixes #17)
- Top items are now sorted by id for stability
- Clear input when closing edit modal
- Use correct request body for create and delete alias requests (fixes #22)

## [v0.0.9] - 2025-06-17

### Fixed

- Sub-second precision is stripped from incoming listens to ensure they can be deleted reliably

## [v0.0.8] - 2025-06-17

### Added

- An album artist can now be set as primary so that they are shown as the album artist in the top albums list
- Add KOITO_FETCH_IMAGES_DURING_IMPORT to config reference

### Changed

- Show a few more items under "Last Played" on the home page
- Importing is now 4-5x faster
- Improved logging and error traces in logs

### Fixed

- Merge selections now function correctly when selecting an item while another is selected
- Use anchor tags for top tracks and top albums
- UI fixes

## [v0.0.7] - 2025-06-16

### Fixed

- Login form now correctly handles special characters
- Update User form now correctly handles special characters
- Delete Listen button is now hidden when not logged in

## [v0.0.6] - 2025-06-16

### Added

- Albums can now be marked as Various Artists

### Fixed

- Artists will now be correctly associated with merged items (fixes #8)

## [v0.0.5] - 2025-06-16

### Added

- Artist MusicBrainz IDs will now be mapped during ListenBrainz and LastFM imports, even when MusicBrainz is disabled
- Merges now support replacing images for artists and albums
- Time listened per item is now displayed on the item page, below the total play count
- More reliable artist MusicBrainz ID mapping when scrobbling

### Changed

- Bump go version to 1.24.2

### Fixed

- Token validation now correctly validates case-insensitive authorization scheme (fixes #7)

## [v0.0.4] - 2025-05-15

### Added

- feat: re-download missing images on request

### Changed

- docs: only run workflow when docs are updated

### Fixed

- fix: don't run docker workflow on branch push

## [v0.0.3] - 2025-05-15

### Added

- Delete listens from the UI
- Better behaved mobile UI

### Changed

- Search now returns 8 items per category instead of 5
- Refuses a config that changes the MusicBrainz rate limit while using the official MusicBrainz URL
- Warns when enabling ListenBrainz relay with missing configuration

### Fixed

- Many mobile UI fixes

## [v0.0.2] - 2025-05-15

### Added

- Configurable CORS policy via KOITO_CORS_ALLOWED_ORIGINS
- A baseline mobile UI

### Changed

- The import source is now saved as the client for the imported listen.
- Non-sensitive query parameters are logged with requests
- Koito version number is embedded through tags

### Fixed

- Account update form now works on enter key

[unreleased]: https://github.com/gabehf/Koito/compare/v0.3.3...HEAD
[v0.3.3]: https://github.com/gabehf/Koito/compare/v0.3.2...v0.3.3
[v0.3.2]: https://github.com/gabehf/Koito/compare/v0.3.1...v0.3.2
[v0.3.1]: https://github.com/gabehf/Koito/compare/v0.3.0...v0.3.1
[v0.3.0]: https://github.com/gabehf/Koito/compare/v0.2.1...v0.3.0
[v0.2.1]: https://github.com/gabehf/Koito/compare/v0.1.10...v0.2.1
[v0.2.0]: https://github.com/gabehf/Koito/compare/v0.1.10...v0.2.0
[v0.1.10]: https://github.com/gabehf/Koito/compare/v0.1.9...v0.1.10
[v0.1.9]: https://github.com/gabehf/Koito/compare/v0.1.8...v0.1.9
[v0.1.8]: https://github.com/gabehf/Koito/compare/v0.1.7...v0.1.8
[v0.1.7]: https://github.com/gabehf/Koito/compare/0.1.6...v0.1.7
[v0.1.6]: https://github.com/gabehf/Koito/compare/0.1.5...v0.1.6
[v0.1.5]: https://github.com/gabehf/Koito/compare/0.1.4...v0.1.5
[v0.1.4]: https://github.com/gabehf/Koito/compare/0.1.3...v0.1.4
[v0.1.3]: https://github.com/gabehf/Koito/compare/0.1.2...v0.1.3
[v0.1.2]: https://github.com/gabehf/Koito/compare/0.1.1...v0.1.2
[v0.1.1]: https://github.com/gabehf/Koito/compare/0.1.0...v0.1.1
[v0.1.0]: https://github.com/gabehf/Koito/compare/v0.0.15...v0.1.0
[v0.0.15]: https://github.com/gabehf/Koito/compare/v0.0.14...v0.0.15
[v0.0.14]: https://github.com/gabehf/Koito/compare/v0.0.13...v0.0.14
[v0.0.13]: https://github.com/gabehf/Koito/compare/v0.0.12...v0.0.13
[v0.0.12]: https://github.com/gabehf/Koito/compare/v0.0.11...v0.0.12
[v0.0.11]: https://github.com/gabehf/Koito/compare/v0.0.10...v0.0.11
[v0.0.10]: https://github.com/gabehf/Koito/compare/v0.0.9...v0.0.10
[v0.0.9]: https://github.com/gabehf/Koito/compare/v0.0.8...v0.0.9
[v0.0.8]: https://github.com/gabehf/Koito/compare/v0.0.7...v0.0.8
[v0.0.7]: https://github.com/gabehf/Koito/compare/v0.0.6...v0.0.7
[v0.0.6]: https://github.com/gabehf/Koito/compare/v0.0.5...v0.0.6
[v0.0.5]: https://github.com/gabehf/Koito/compare/v0.0.4...v0.0.5
[v0.0.4]: https://github.com/gabehf/Koito/compare/v0.0.3...v0.0.4
[v0.0.3]: https://github.com/gabehf/Koito/compare/v0.0.2...v0.0.3
[v0.0.2]: https://github.com/gabehf/Koito/compare/fc9054b78cd03ca8079808ba256c704452f69106...v0.0.2