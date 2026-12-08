# RomM for Silo

Browse and play your RomM library in the ATTMonk Silo fork. EmulatorJS 4.2.3,
cores and platform illustrations are bundled; games, artwork and firmware come
from your RomM server. Builds use Silo Plugin SDK v0.40.0.

## Setup

1. Install the matching `.silo-plugin.zip` and set **RomM server → URL**.
   The address must be reachable from Silo and your browser.
2. Open **Games → Sign in to RomM**, sign in with your RomM account or SSO,
   match the approval code and approve **Silo Games**. Keep Games open until
   the connection is confirmed.
3. If device approval is unavailable, expand **Use a token or pairing code**.
   Required scopes: `me.read`, `roms.read`, `platforms.read`, `collections.read`,
   `firmware.read`, `assets.read`, `assets.write`.

Device approval uses `/api/auth/device/`, verified against RomM 5.4. Pending
approvals expire in memory; restart an unfinished approval after a plugin restart.
Completed connections survive restarts. Each Silo account/profile explicitly
connects its own RomM account. Names, emails and Silo sign-in never grant RomM
access. Reconnecting or changing the server invalidates existing play sessions.

## Library and playback

Search, collections, alphabetical/recent sorting and the playable filter apply
before pagination. Cover size and platform visibility are saved per connected
profile; browser Back restores the current gallery. ROMs sharing a RomM metadata
identity appear together. **ROM version** chooses a region/revision and its own
compatible progress without changing your RomM preference.

A missing ROM keeps its metadata but cannot launch. Restore the RomM mount, run
a quick scan there, then choose **Check again**. The plugin does not scan storage.
Firmware must already be installed in RomM. Multi-file discs use RomM's package.
PSP and DOS require an isolated player window with SharedArrayBuffer support.
The player permits `unsafe-eval` for the pinned Emscripten runtime; the library
does not. Compatibility and performance depend on the core, game and browser.

## Saves and recovery

Sessions bind the Silo profile, RomM user, ROM and exact emulator version. Only
matching saves/states resume automatically; saves from other cores are retained.
Progress is captured every 30 seconds, on Save progress, page hiding and
Save & exit. An IndexedDB outbox retains failed uploads for retry when that game
reopens with the same connection. **Save & exit** waits for acknowledgement and
lets you explicitly leave with local progress after failure.

Clearing site data removes pending progress. Reconnecting creates a new outbox
namespace, so sync pending progress first. Browser termination or power loss can
lose progress since the last local capture.

ROMs are limited to 2 GiB; each save/state to 128 MiB. The shared upload queue
allows eight unfinished uploads and 256 MiB of payload. Successful uploads release
their payload and pending slot immediately. Compact retry receipts last up to
ten minutes, with the oldest evicted when the 1,024-entry queue is full. Failed
uploads keep their chunks so a final request can retry without sending them again.

## Storage and host requirements

Persist `/var/lib/continuum/plugins/<plugin_id>` using the identity in
[manifest.json](manifest.json), or set `ROMM_DATA_DIR`. Back up `credentials.key`
and `links.json` together; losing the AES-GCM key requires reconnecting accounts.
Tokens stay server-side. Use one Silo installation per data directory.

The plugin stays running for game sessions and the loopback asset relay.
Large assets require the ATTMonk Silo stream relay and player isolation headers.
Library/account requests have an eight-second budget; a timeout keeps saved
connections intact. The Account page confirms a saved link, not reachability.

## Development and releases

```sh
./scripts/verify-release.sh
./scripts/build-release.sh
go run ./cmd/devserver --fixture
PLAYWRIGHT_PATH=/path/to/node_modules/playwright node scripts/browser-smoke.cjs
PLAYWRIGHT_PATH=/path/to/node_modules/playwright node scripts/library-browser.cjs
```

The fixture uses an original diagnostic NES cartridge and synthetic library,
with no real account. Browser checks exercise WASM startup, saves, resume,
offline retry and library navigation. Physical controllers and a live RomM
installation remain deployment checks.

A `feat`/`fix` push to `main` releases through the `attmonk-ci` GitHub App and
updates the catalog. See [third-party licenses and sources](THIRD_PARTY.md).
