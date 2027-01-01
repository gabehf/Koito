# Kebab

Kebab is a fork of [Koito](https://github.com/gabehf/Koito) with additional ListenBrainz-compatible GET endpoints (from upstream PR #382) and outgoing webhooks.

- Image: `ghcr.io/bl4zee1g/kebab:latest`
- Same database and configuration as Koito (`/etc/kebab/koito.db`; database filename kept as `koito.db` for compatibility).
- Environment variables and build args use the `KEBAB_` prefix (for example `KEBAB_CORS_ALLOWED_ORIGINS`, `KEBAB_CONFIG_DIR`, `KEBAB_VERSION`).
- Existing Koito web API and ListenBrainz submission endpoints are unchanged.

## Added ListenBrainz GET endpoints

All use the existing ListenBrainz API key (`Authorization: Token <key>`) and `{user_name}` must match the instance's username.

- `GET /apis/listenbrainz/1/user/{user_name}/listens`
- `GET /apis/listenbrainz/1/user/{user_name}/playing-now`
- `GET /apis/listenbrainz/1/user/{user_name}/listen-count`
- `GET /apis/listenbrainz/1/user/{user_name}/following`
- `GET /apis/listenbrainz/1/stats/user/{user_name}/artists`
- `GET /apis/listenbrainz/1/stats/user/{user_name}/releases`
- `GET /apis/listenbrainz/1/stats/user/{user_name}/recordings`
- `GET /apis/listenbrainz/1/stats/user/{user_name}/listening-activity`
- `GET /apis/listenbrainz/1/feedback/user/{user_name}/get-feedback`
- `POST /apis/listenbrainz/1/feedback/recording-feedback` (accepts `recording_mbid` or a Kebab-issued `recording_msid`; unknown IDs are accepted as a no-op so clients like Pano do not stall)

`playing-now` includes `started_at` (Unix seconds) and `startedPlayingAt` (RFC3339) on the listen. The web API's `/apis/web/v1/now-playing` also includes `startedPlayingAt` alongside `started_at`.

## Live WebSocket

`wss://<host>/apis/web/v1/socket` is a small Lanyard-style socket for the static site:

- Server sends `{ "op": 1, "d": { "heartbeat_interval": 30000 } }` on connect.
- Server sends `{ "op": 0, "t": "INIT_STATE", "d": { "type": "init" } }` right after hello.
- On new listens, now-playing starts, or now-playing expiry, server pushes `{ "op": 0, "t": "PRESENCE_UPDATE", "d": { "type": "listen" | "now_playing" | "now_playing_stopped", ... } }`.
- Client may send `{ "op": 3 }` heartbeats; they are accepted and ignored.

## Webhook

Set `KEBAB_WEBHOOK_URL` to receive JSON events:

- `event: "now_playing"` — a client submitted `playing_now` (includes `started_at` and `startedPlayingAt`).
- `event: "listen"` — a listen was saved (includes `listened_at`).

`playing-now` and listen responses include a stable `recording_msid` per track. `submit-listens` returns the generated `recording_msid` for `playing_now` so clients can send feedback for tracks without a MusicBrainz ID.

Payload includes `timestamp`, `user`, `listen_type`, `client`, and normalized `track` metadata (`id`, `title`, `artist`, `artists`, `release`, `duration`, MusicBrainz IDs). Set `KEBAB_WEBHOOK_SECRET` to sign the raw body with HMAC-SHA256, sent as `X-Kebab-Signature: sha256=<hex>`. `X-Kebab-Event` carries the event name. Imports never emit webhooks.

<div align="center">
  
![Koito logo](https://github.com/user-attachments/assets/bd69a050-b40f-4da7-8ff1-4607554bfd6d)

_Koito (小糸) is a Japanese surname. It is also homophonous with the words 恋と (koi to), meaning "and/with love"._

</div>

<div align="center">
  
  [![Ko-Fi](https://img.shields.io/badge/Ko--fi-F16061?style=for-the-badge&logo=ko-fi&logoColor=white)](https://ko-fi.com/gabehf)
  
</div>

Koito is a modern, themeable ListenBrainz-compatible scrobbler for self-hosters who want control over their data and insights into their listening habits.
It supports relaying to other compatible scrobblers, so you can try it safely without replacing your current setup.

> This project is under active development and still considered "unstable", which means the main branch can be unusable at times, and some breaking changes may occur. If you don't want to replace your current scrobbler
> with Koito quite yet, you can [set up a relay](https://koito.io/guides/scrobbler/#set-up-a-relay) from Koito to another ListenBrainz-compatible
> scrobbler. This is what I've been doing for the entire development of this app and it hasn't failed me once. Or, you can always use something
> like [multi-scrobbler](https://github.com/FoxxMD/multi-scrobbler).

## Features

- ⚡ More performant than similar software
- 🖌️ Sleek UI
- 🔁 Compatible with anything that scrobbles to ListenBrainz
- 🔌 Easy relay to your existing setup
- 📂 Import support for Maloja, ListenBrainz, LastFM, and Spotify

## Demo

You can view my public instance with my listening data at https://koito.mnrva.dev

## Screenshots

![screenshot one](assets/screenshot1_2.png)
![screenshot two](assets/screenshot2.png)
![screenshot three](assets/screenshot3.png)

## Installation

See the [installation guide](https://koito.io/guides/installation/), or, if you just want to cut to the chase, use this docker compose file with a minimal configuration:

```yaml
services:
  koito:
    image: gabehf/koito:latest
    container_name: koito
    ports:
      - "4110:4110"
    volumes:
      - ./koito:/etc/kebab
    restart: unless-stopped
```

## Importing Data

See the [data importing guide](https://koito.io/guides/importing/) in the docs.

Before importing, it is recommended you set up any image sources you want to have enabled. You can view the configuration options for image sources in the full list of configuration options.

## Full list of configuration options

See the [configuration reference](https://koito.io/reference/configuration/) in the docs.

## Contributing

There are currently some known issues that I am actively working on, in addition to adding new features. If you want to contribute (especially more and more robust testing) feel free to fork the repository and make a pull request with your changes.

If you have any feature ideas, open a GitHub issue to let me know. I'm sorting through ideas to decide which data visualizations and customization options to add next.

You can also donate money to me, @gabehf, the primary developer, via the "sponsor" or "ko-fi" buttons, and I will spend that money on luxurious trips and fine cuisine in foreign countries, or rent.

## Albums that fueled development + notes

More relevant here than any of my other projects...

Not just during development, you can see my complete listening data on my [live demo instance](https://koito.mnrva.dev).

#### Random notes

- I find it a little annoying when READMEs use emoji but everyone else is doing it so I felt like I had to...
- About 50% of the reason I built this was minor/not-so-minor greivances with Maloja. Could I have just contributed to Maloja? Maybe, but I like building stuff and I like Koito's UI a lot more anyways.
