# Milestone 18: Pi deploy

**Status:** draft · **Branch:** feature/pi-deploy
<!-- Status: draft → red-teamed → in-progress → done -->

Drafted on 2026-10-25 on `refactor/domain-packages` while milestone 17 was in progress, so the decisions below are written down rather than kept in a session's memory. Implementation starts on `feature/pi-deploy`, branched from `main` after milestone 17 merges.

## Why

Roundtrip only runs on the desktop today, so packing needs the desktop switched on and the development server running, and test trips and real trips share one database. Running it on the Raspberry Pi that already hosts go-tiimit makes it always available at home and separates real data from testing. This serves every step of the flow in `../user-flows.md`, most directly step 4, Gather items, and step 6, Pack, which happen around the house with a phone.

## Decided

- Home network only. Roundtrip has no login, so it must not be reachable from the internet, even though go-tiimit on the same Pi is public through nginx.
- Deploy works like go-tiimit's `deploy.sh` (test, cross-compile, copy, restart), with these improvements: a database snapshot before each restart, the systemd unit kept in this repository, its own system user on the Pi, a check that the new version answers after the restart, and the commit it was built from shown in the log.
- The Pi's database is seeded once from the desktop database: the two real trips and the basics are kept, and test trips are removed first with `make reset-trips KEEP=...`. After that the Pi holds the real data and the desktop is for testing only.
- Backups: the Pi takes a snapshot once or twice a week and keeps the newest 3. Each deploy also copies the snapshot it just took to the desktop, which is the off-Pi copy.
- Snapshots are taken with SQLite's own backup, never by copying the file, because the database runs in WAL mode and a plain copy of a live file can be incomplete.

## Scope

- **In:**
  - A deploy script and its config, modelled on go-tiimit's
  - A systemd unit and an example environment file in the repository
  - Seeding the Pi from the cleaned desktop database
  - A snapshot before each deploy, copied to the desktop
  - Scheduled snapshots on the Pi, keeping 3
  - Written steps for restoring a snapshot, rehearsed once
  - Checking that Roundtrip is not reachable from outside the home network
- **Out:**
  - Access from outside the home network, the `roundtrip.tiumo.fi` domain and login. The current plan is to expose it later through the same nginx setup as go-tiimit, once there is auth. Alternatives discussed on 2026-10-25 (Tailscale, which needs no public exposure; Cloudflare Tunnel with Access, which adds Google login without app code) are worth a look when that milestone starts.
  - A "DEV" badge on the desktop version (wanted, but later)
  - Backups for go-tiimit's database (a separate chore in that repository; the same snapshot approach applies)
  - Backups anywhere other than the desktop
  - Automatic rollback, CI and containers

## Acceptance conditions (BDD)

Most of these check the Pi, the router and the deploy script, which a `go test` cannot observe, so they are checked by hand.

### S1: Parent packs with the desktop switched off
- Given the desktop is off
- And the phone is on the home Wi-Fi
- When Parent 1 opens the bookmarked Roundtrip address
- Then the trips list shows the two real trips
- And no test trips are listed

Verification: manual

### S2: Roundtrip is back after the Pi restarts
- Given the Pi has lost power and started again
- When Parent 1 opens Roundtrip on the phone
- Then the trips list shows as before
- And nobody had to log in to the Pi to start it

Verification: manual

### S3: Roundtrip cannot be reached from the internet
- Given the phone is on mobile data with Wi-Fi off
- When Parent 1 tries to open Roundtrip through the home's public address, including through go-tiimit's domain
- Then Roundtrip does not answer
- And go-tiimit still works as before

Verification: manual

### S4: A deploy keeps the data and leaves a copy on the desktop
- Given the Pi holds real trips
- When a new version is deployed
- Then the trips are all still there afterwards
- And a copy of the database from just before the deploy is on the desktop

Verification: manual

### S5: Failing tests stop a deploy
- Given a test fails on the desktop
- When the deploy is started
- Then nothing is copied to the Pi
- And the running version keeps working

Verification: manual

### S6: A version that does not start is reported
- Given a new version that does not answer after it starts
- When it is deployed
- Then the deploy ends with a clear failure message
- And the message says how to put the previous version and its snapshot back

Verification: manual

### S7: The Pi keeps its last 3 snapshots
- Given scheduled snapshots have run more than 3 times
- When the snapshot folder on the Pi is checked
- Then it holds exactly the newest 3 snapshots

Verification: manual

### S8: A snapshot can be restored
- Given a snapshot taken before some trips were changed
- When the written restore steps are followed
- Then Roundtrip shows the trips as they were when the snapshot was taken

Verification: manual (rehearsed once; a backup that has never been restored is not yet known to work)

## Open questions

- Q1: Could nginx on the Pi send outside traffic to Roundtrip, for example through a catch-all server block? Human-PM provides go-tiimit's nginx and deploy configs when the milestone starts.
- Q2: Which port does go-tiimit use, and which one does Roundtrip take?
- Q3: Where do the binary and the database live on the Pi? Match go-tiimit's folder layout, or use `/var/lib/roundtrip` for the database?
- Q4: Snapshots weekly or twice a week? Only deploys put a copy on the desktop, so how long a gap without an off-Pi copy is acceptable?
- Q5: Does the router already give the Pi a fixed address? It probably does, since go-tiimit's port forwarding needs one.
- Q6: Restore steps written in a document only, or also a `make` target?
