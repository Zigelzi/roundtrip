# Milestone 18: Pi deploy

**Status:** done · **Branch:** feature/pi-deploy
<!-- Status: draft → red-teamed → in-progress → done -->

Drafted on 2026-10-25 on `refactor/domain-packages` while milestone 17 was in progress, so the decisions below are written down rather than kept in a session's memory. Implementation starts on `feature/pi-deploy`, branched from `main` after milestone 17 merges. Red-teamed and refined on 2026-10-25.

## Why

Roundtrip only runs on the desktop today, so packing needs the desktop switched on and the development server running, and test trips and real trips share one database. Running it on the Raspberry Pi that already hosts go-tiimit makes it always available at home and separates real data from testing. This serves every step of the flow in `../user-flows.md`, most directly step 4, Gather items, and step 6, Pack, which happen around the house with a phone.

## Decided

- Home network only. Roundtrip has no login, so it must not be reachable from the internet, even though go-tiimit on the same Pi is public through nginx. Two layers keep it private: the router forwards only 80 and 443 to the Pi, and the Pi's firewall allows Roundtrip's port 8090 from the home network only (R1).
- Deploy works like go-tiimit's `deploy.sh` (test, cross-compile, copy, restart), with these improvements: a database snapshot before each restart, the systemd unit kept in this repository, its own system user on the Pi, a check that the new version answers after the restart, and the commit it was built from shown in the log.
- Deploys only from a clean `main`: no uncommitted changes, no feature branches (R7, C4).
- The Pi's database is seeded once from the desktop database: the real trips and the basics are kept, and test trips are removed first with `make reset-trips KEEP=...`. After that the Pi holds the real data and the desktop is for testing only.
- Snapshots: the Pi takes one weekly, and one before each deploy, in two separate folders that each keep their newest 3 (R6, C5).
- Snapshots are taken with SQLite's own backup, never by copying the file, because the database runs in WAL mode and a plain copy of a live file can be incomplete.
- Accepted risk: every snapshot lives on the Pi's SD card, so a failed card loses all data (R12).

## Scope

- **In:**
  - A deploy script and its config, modelled on go-tiimit's
  - A systemd unit and an example environment file in the repository
  - One Pi-side script, kept in the repository, that does the steps needing root (snapshot, install, restart); the deploy user may run only that script with sudo (R2)
  - Seeding the Pi from the cleaned desktop database, as written steps (R3)
  - A snapshot before each deploy, on the Pi
  - Weekly snapshots on the Pi, keeping 3
  - The app writes which version it is to the Pi's log at startup (R7)
  - Written one-time setup and restore steps, with the restore rehearsed once
  - Checking that Roundtrip is not reachable from outside the home network
- **Out:**
  - Access from outside the home network, the `roundtrip.tiumo.fi` domain and login. The current plan is to expose it later through the same nginx setup as go-tiimit, once there is auth. Hard rule for that milestone: no nginx route to Roundtrip before login works, because this public repository says it has none (R14). Alternatives discussed on 2026-10-25 (Tailscale, which needs no public exposure; Cloudflare Tunnel with Access, which adds Google login without app code) are worth a look when that milestone starts.
  - Copies of snapshots off the Pi, including to the desktop (deferred by Human-PM, C6; see R12)
  - A "DEV" badge on the desktop version (wanted, but later)
  - Backups for go-tiimit's database (a separate chore in that repository; the same snapshot approach applies)
  - Automatic rollback, CI and containers
  - Opening SSH less widely: port 22 is allowed from anywhere by the Pi's firewall, but the router does not forward it (C1)

## Acceptance conditions (BDD)

Most of these check the Pi, the router and the deploy script, which a `go test` cannot observe, so they are checked by hand. How each is checked is in Test notes.

### S1: Parent packs with the desktop switched off
- Given the desktop is off
- And the phone is on the home Wi-Fi
- When Parent 1 opens the bookmarked Roundtrip address
- Then the trips list shows the real trips kept from the desktop
- And no test trips are listed

Verification: manual

### S2: Roundtrip is back after the Pi restarts
- Given the Pi has restarted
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

### S4: A deploy keeps the data and leaves a snapshot
- Given the Pi holds real trips
- When a new version is deployed
- Then the same trips are there afterwards as before
- And a snapshot of the database from just before the deploy is on the Pi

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
- Then the deploy ends with a failure message naming the step that failed
- And the message says how to put the previous version and its snapshot back

Verification: manual

### S7: The Pi keeps its last 3 weekly snapshots
- Given weekly snapshots have run more than 3 times
- When the weekly snapshot folder on the Pi is checked
- Then it holds exactly the newest 3 snapshots
- And deploys have not removed any of them

Verification: manual

### S8: A snapshot can be restored
- Given a snapshot taken before some trips were changed
- When the written restore steps are followed
- Then Roundtrip shows the trips as they were when the snapshot was taken

Verification: manual

### S9: The Pi's log shows which version is running
- Given a version was deployed
- When Parent 1 reads Roundtrip's log on the Pi
- Then the log names the commit that version was built from

Verification: manual

### S10: Unsaved or unmerged work is not deployed
- Given the desktop has uncommitted changes, or is on a branch other than `main`
- When the deploy is started
- Then the deploy stops and says why
- And nothing is copied to the Pi

Verification: manual

## Test notes

- S1: take the trip count on the desktop after `make reset-trips` and before seeding, and compare it with the Pi.
- S2: restart with `sudo reboot`, not by pulling the power, which risks the SD card (R11).
- S3: from mobile data, try `http://<public address>:8090`, `https://tiumo.fi:8090`, and `https://tiumo.fi` (go-tiimit should answer). Then check IPv6, which port forwarding does not cover: `ip -6 addr show scope global` on the Pi. No output settles it; with an address, the router's IPv6 firewall must be on, or SSH (allowed from anywhere by the Pi's firewall) is reachable from the internet. Raised by the security review before merge (R14).
- S4: count the trips on the phone before the deploy and after it. List the deploy snapshot folder on the Pi.
- S5: add a deliberately failing test, start the deploy, check that the binary on the Pi kept its old timestamp, then remove the test.
- S6: put 9 names in `FAMILY_NAMES` in the Pi's environment file, more than the family has members, so the app refuses to start, and deploy (R5). Remove them afterwards. The deploy exits with an error.
- S7: run the weekly snapshot job by hand 4 times, and deploy once in between (R6).
- S8: rehearsed once; a backup that has never been restored is not yet known to work.
- S9: `sudo journalctl -u roundtrip -n 20` on the Pi, and compare with `git log -1` on the desktop.
- S10: make an uncommitted change and deploy; then switch to a branch and deploy.

## Decisions log

Red-team findings (2026-10-25), with Human-PM's decisions:
- **R1 Listen on all addresses, firewall decides.** The app listens on `:8090`. The Pi's firewall is already active and blocks incoming traffic by default, IPv6 included, so one rule allowing 8090 from `192.168.50.0/24` keeps it private. That rule lives in the setup steps. This replaced the red-team's first suggestion (listen on the Pi's IPv4 address only), which needed systemd to wait for the network at boot.
- **R2 One root-owned Pi-side script.** sudo rules must match each command exactly, so timestamped snapshot names would need wildcards (go-tiimit's backlog item 4). The snapshot, prune, install and restart steps live in one script in this repository, installed on the Pi once by hand and owned by root, and the deploy user may run only that script with sudo. Snapshots use the `sqlite3` already on the Pi (C2), run as Roundtrip's own user, so the database's side files never end up owned by root.
- **R3 Seeding is a written one-time procedure**, in this order: reset test trips on the desktop, take a copy with `.backup`, stop the service on the Pi, remove any old database files (including the side files), copy, set the owner, start. Not a script, since it runs once (C7).
- **R4 Rollback is written down, not automatic.** Restoring a snapshot loses anything written after it, and the restore steps say so. The Pi keeps one previous binary, not a growing pile.
- **R5 S6 is tested by breaking the config**, not the code: too many names in `FAMILY_NAMES` makes the app exit at startup. The deploy checks from the desktop that the app answers, retrying for a few seconds, since systemd restarts a crashing app.
- **R6 Two snapshot folders, newest 3 in each** (C5, option B, taken as the default): weekly snapshots keep 3 weeks of history however often deploys happen.
- **R7 The deploy refuses uncommitted changes and branches other than `main`.** The app writes the commit it was built from to its log at startup, so S9 can be checked. Go records the commit in the binary by itself.
- **R8 The "did it start" check runs from the desktop** against the Pi's home-network address, the same route the phone takes.
- **R9 Not applicable.** It was about a desktop backup folder inside WSL; desktop copies are deferred (C6).
- **R10 The weekly timer catches up after a power cut** (`Persistent=true`), since the Pi 3B+ has no battery clock (C8). Declined: waiting for the clock to sync before pruning, which adds code for an unlikely case.
- **R11 Scenario wording**: S1 no longer says "two", S4 compares before and after, S2 uses a reboot, and how each is tested moved here to Test notes.
- **R12 Accepted risk: all snapshots are on the SD card.** If the card fails, the data is lost. Copies off the Pi are a follow-up (Out).
- **R13 Committed feature branches can be deployed on request** (`ALLOW_BRANCH=1`, found while building slice 2). Without it a milestone could not be checked on the Pi before merging, and merging comes only after it is checked. Uncommitted changes are still refused. Proposed by the main session; Human-PM can veto.
- **R14 Security review of what gets pushed** (2026-10-28, on Human-PM's request): no secrets, no family names, the SSH user only in the gitignored config; safe to push. Two follow-ups taken: S3 now checks SSH over IPv6, not only port 8090, and "no nginx route before login" is a hard rule in Out. LAN addresses stay (they only help someone already on the home network).

Open questions, resolved:
- **Q1 nginx cannot reach Roundtrip.** Port 80 serves the default static page and redirects tiumo.fi to https; port 443 serves only tiumo.fi, proxied to go-tiimit on `localhost:8080`. Nothing points at 8090.
- **Q2 Port 8090** (go-tiimit uses 8080, local only).
- **Q3 go-tiimit's layout:** binary in `/opt/roundtrip`, database and snapshots in `/var/lib/roundtrip`, service user `roundtrip`.
- **Q4 Weekly snapshots.**
- **Q5 The Pi has a fixed address**, `192.168.50.56`.
- **Q6 Restore steps as a document**, no `make` target.

Clarifying answers (2026-10-25): C1 the router forwards only 80 and 443 to the Pi; IPv6 checked on 2026-10-28: the Pi has no internet IPv6 address (`ip -6 addr show scope global` prints nothing), so nothing on it is reachable over IPv6. UPnP not checked. C2 `sqlite3` is already on the Pi. C3 the Pi's firewall (ufw) is active, allowing only 22, 80 and 443. C4 deploy from `main` only. C5 option B. C6 no desktop copies for now. C7 seeding as written steps. C8 Raspberry Pi 3 Model B+, no battery clock, clock synced over the network, time zone Europe/Helsinki. C9 home network `192.168.50.0/24`.

## Slices

Each slice ends with a check on the phone before the next starts.

1. **Running on the Pi.** Systemd unit, environment file example, the Pi-side script (install and restart only), the deploy script (tests, build, copy, install, check it answers), one-time setup and seeding steps. Human-PM runs the setup on the Pi. Covers S1, S2, S3, S5, S6.
2. **Safe deploys.** Snapshot before each deploy, keeping 3; clean `main` check; the version in the log; the restore steps, moved here from slice 3 because S6's failure message points at them. A committed feature branch can be deployed with `ALLOW_BRANCH=1`, so a milestone can be checked on the phones before it merges (R13). Covers S4, S9, S10.
3. **Weekly snapshots and restore rehearsal.** The weekly timer and pruning, and rehearsing the restore steps. Covers S7, S8.
