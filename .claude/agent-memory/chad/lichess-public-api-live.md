---
name: lichess-public-api-live
description: Verified behaviour of Lichess's anonymous API for watching a user's live game from a browser (CORS, 3-ply delay, NDJSON shapes, embeds), checked 2026-12-07 against lila master
metadata:
  type: reference
---

Checked with curl, a Node recorder and lila source (modules/round/src/main/ApiMoveStream.scala, app/controllers/Api.scala, Game.scala, Analyse.scala, modules/api/src/main/TextLpvExpand.scala) on 2026-12-07.

- **CORS:** `/api/user/{name}`, `/api/users/status`, `/api/user/{name}/current-game` and `/api/stream/game/{id}` all send `access-control-allow-origin: *` and need no token. HTML pages sit behind a Cloudflare challenge (403 to curl), so embed pages can't be probed with curl; read lila source instead.
- **Detection:** `/api/users/status?ids=x&withGameMetas=true` returns `playing: {id, clock: "10+0"}` (an object; `withGameIds` instead gives `playing: true, playingId`). Docs call it very cheap, pollable every 5 s. But for StoneChessGo it once returned only `playing: true` with no id (lila fills the id from `lastPlayedPlayingId`), so fall back to `/api/user/{name}/current-game` with `Accept: application/json` (status `created`/`started` means in progress; `clock.initial` is in seconds). Seen 2026-12-08; a later game of the same bot did carry the id. `/api/stream/games-by-users` only emits games where *both* players are in the list: useless for a bot vs arbitrary opponents.
- **3-ply delay:** `/api/stream/game/{id}` delays every anonymous/OAuth consumer by 3 plies when the game has a clock and is playable (`sliding(4).headOption`; only a lila secret key or the t3 user skip it). On finish it pushes the final game JSON plus three `{}` so the last moves flush. `current-game` is delayed by 3 too. So clocks (`wc`/`bc`, integer seconds) belong to a position 3 plies old: don't tick them locally.
- **Stream shape:** line 1 is the "immutable" game head (id, variant, speed, perf, rated, source, createdAt, players with rating) with no fen, turns, status or clock config. Then `{fen, lm?, wc, bc}` per position (`lm` is UCI; castling seen as e1g1). Final line is the full head with fen, turns, status{id,name}, winner, ratingDiff, provisional. Whole history arrives as one burst in the first few `read()` chunks (~1 ms), then one move per chunk. 8 concurrent streams per IP (429 beyond).
- **Embeds:** `/embed/game/{id}` is lichess-pgn-viewer over a PGN cached 10 min: not live. Only `/tv/{channel}/frame` is live, and it shows the channel's featured game, not a chosen one.
- **API rules:** one request at a time; on 429 wait a minute; requests MUST carry a User-Agent naming the app (browsers can't set it; server fetches should).

**How to apply:** design any live-game feature around the delay and the burst; don't re-probe these unless lila changes.
