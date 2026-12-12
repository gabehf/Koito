---
title: Contributing
description: How to set up a Koito instance for development with hot module reload.
---

## Configuring local development server

This is very similar the to [installation guide](/guides/installation/#build-from-source).

Install dependencies `make`, `yarn`, and `libvips-dev`.

If you'd like to run on a different port (say, because you already have a running local docker deployment), edit `.env` so that it contains a port other than 4110.
```
KOITO_LISTEN_PORT=4111
```

In separate terminals:
```
CGO_ENABLED=1 go run ./cmd/api/main.go
```
and
```
cd client && yarn dev
```

The front end should now be available with hot module reload and instantly reflect React changes. Connect to [http://localhost:5173/](http://localhost:5173/)

# Building the documentation
If you are interested in making documentation changes, build it separately.

```
cd ~/git/Koito/docs
yarn install
yarn dev
```
Connect to [http://localhost:4321](http://localhost:4321)
