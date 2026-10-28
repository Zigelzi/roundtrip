# Deploying Roundtrip to the Pi

Roundtrip runs on the Raspberry Pi that also hosts go-tiimit, reachable from the home network only. Milestone 18 (`spec/milestones/18-pi-deploy.md`) has the decisions behind this setup.

| Thing | Where |
|---|---|
| Open it | `http://192.168.50.56:8090` (bookmark this on the phones) |
| Binary | `/opt/roundtrip/roundtrip`, owned by root; the one before it is `roundtrip.previous` |
| Database | `/var/lib/roundtrip/roundtrip.db`, owned by the `roundtrip` user |
| Settings | `/etc/roundtrip/roundtrip.env`, from `deploy/roundtrip.env.example` |
| Service | `roundtrip.service`, from `deploy/roundtrip.service` |
| Root steps for deploys | `/usr/local/sbin/roundtrip-pi`, from `deploy/roundtrip-pi` |
| Logs | `sudo journalctl -u roundtrip -n 50` |
| Snapshots | `/var/lib/roundtrip/snapshots/deploy`, one taken before each deploy, and `/var/lib/roundtrip/snapshots/weekly`, one every Monday at 04:00; each keeps its newest 3 |
| Look at the data | `sudo -u roundtrip sqlite3 /var/lib/roundtrip/roundtrip.db` |

## One-time setup

Done once, by hand, with your sudo password. Run `make deploy` only after the seeding below.

On the desktop, copy the files the Pi needs:

```bash
ssh <user>@192.168.50.56 mkdir -p roundtrip-setup
scp deploy/roundtrip.service deploy/roundtrip-snapshot.service deploy/roundtrip-snapshot.timer deploy/roundtrip.env.example deploy/roundtrip-pi deploy/sudoers <user>@192.168.50.56:roundtrip-setup/
```

On the Pi:

```bash
cd ~/roundtrip-setup

# 1. A system user that owns the running app and the data. Nobody can log in as it.
sudo useradd --system --no-create-home --shell /usr/sbin/nologin roundtrip

# 2. Folders: the binary is root's, the data is roundtrip's.
sudo install -d -o root -g root -m 755 /opt/roundtrip /etc/roundtrip
sudo install -d -o roundtrip -g roundtrip -m 750 /var/lib/roundtrip

# 3. Settings, service and the root script.
sudo install -o root -g root -m 600 roundtrip.env.example /etc/roundtrip/roundtrip.env
sudoedit /etc/roundtrip/roundtrip.env   # check the values; the example's fit as they are
sudo install -o root -g root -m 644 roundtrip.service /etc/systemd/system/roundtrip.service
sudo install -o root -g root -m 755 roundtrip-pi /usr/local/sbin/roundtrip-pi
sudo systemctl daemon-reload
sudo systemctl enable roundtrip

# 4. Weekly snapshots: the timer starts the snapshot service every Monday at 04:00.
sudo install -o root -g root -m 644 roundtrip-snapshot.service roundtrip-snapshot.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now roundtrip-snapshot.timer

# 5. Let deploys run the root script without a password. visudo -c checks the
#    syntax first: a broken sudoers file can lock you out of sudo.
sed "s/DEPLOY_USER/$USER/" sudoers > roundtrip-deploy
sudo visudo -cf roundtrip-deploy
sudo install -o root -g root -m 440 roundtrip-deploy /etc/sudoers.d/roundtrip-deploy
sudo -k                                            # forget the password typed above, so the check is honest
sudo -n -l /usr/local/sbin/roundtrip-pi install   # prints the command if allowed without a password

# 6. Firewall: port 8090 from the home network only.
sudo ufw allow from 192.168.50.0/24 to any port 8090 proto tcp comment 'roundtrip, home network only'
sudo ufw status

cd ~ && rm -r roundtrip-setup
```

On the desktop, copy `deploy/deploy.conf.example` to `deploy/deploy.conf` and fill in your SSH user.

When `deploy/roundtrip-pi` or `deploy/sudoers` changes in the repository, copy and install that file again the same way: deploys never update them, because a deploy that could rewrite the root script could do anything as root.

## Seed the database (once)

The Pi starts with the real trips from the desktop; after that the desktop is for testing only. A plain copy of `roundtrip.db` would miss recent changes, which sit in the `-wal` file beside it, so the copy is taken with SQLite's `.backup`.

On the desktop:

```bash
make reset-trips KEEP=<ids of the real trips>
mkdir -p build
sqlite3 roundtrip.db ".backup 'build/seed.db'"
sqlite3 build/seed.db "select count(*) from trip"   # note this number
scp build/seed.db <user>@192.168.50.56:roundtrip-seed.db
```

On the Pi:

```bash
sudo systemctl stop roundtrip
sudo rm -f /var/lib/roundtrip/roundtrip.db /var/lib/roundtrip/roundtrip.db-wal /var/lib/roundtrip/roundtrip.db-shm
sudo install -o roundtrip -g roundtrip -m 640 ~/roundtrip-seed.db /var/lib/roundtrip/roundtrip.db
rm ~/roundtrip-seed.db
```

Old `-wal` and `-shm` files must go too: left beside a different database they can damage it. If Roundtrip is already installed, start it with `sudo systemctl start roundtrip`; on the first setup, `make deploy` starts it.

## Deploying

```bash
make deploy
```

Deploys only committed work on `main`. To check a feature branch on the phones before it merges, commit it and run `ALLOW_BRANCH=1 make deploy`; uncommitted changes are refused either way.

It stops at the first step that fails and says which one:

1. Checks there are no uncommitted changes or new files, and that this is `main`.
2. Runs the tests. A failing test stops the deploy before anything reaches the Pi.
3. Checks the Pi is 64-bit ARM.
4. Builds for the Pi (`make build-pi`) and checks the build matches the commit.
5. Copies the binary to your home folder on the Pi.
6. Runs `roundtrip-pi install` on the Pi: takes a snapshot of the database into `/var/lib/roundtrip/snapshots/deploy` (keeping the newest 3), keeps the running binary as `roundtrip.previous`, swaps in the new one and restarts. The new version applies any database migrations as it starts.
7. Checks from the desktop that Roundtrip answers on the home network, as a phone would.

The running version is in the log on the Pi, as `roundtrip version <commit>`:

```bash
sudo journalctl -u roundtrip -n 20 | grep version
```

## Weekly snapshots

Every Monday at 04:00 the Pi takes a snapshot into `/var/lib/roundtrip/snapshots/weekly` and keeps the newest 3, so a mistake can be undone back to about three weeks, however often deploys happen. If the Pi is off at that time, the snapshot is taken when it starts again.

```bash
systemctl list-timers roundtrip-snapshot.timer           # when it runs next, and last ran
sudo journalctl -u roundtrip-snapshot -n 20              # what the last runs did
sudo systemctl start roundtrip-snapshot.service          # take one now
```

## If a deploy fails

The deploy prints what to run. In short, on the Pi:

```bash
sudo journalctl -u roundtrip -n 50                        # why it failed
sudo systemctl stop roundtrip                             # a running binary cannot be overwritten
sudo cp -p /opt/roundtrip/roundtrip.previous /opt/roundtrip/roundtrip
# If the failed version added a database migration, restore a snapshot now,
# before starting: see below.
sudo systemctl reset-failed roundtrip                     # clears systemd's record of the failures
sudo systemctl start roundtrip
```

Putting the previous binary back does not undo a migration the new version already ran. The previous version may still start on the newer database and then misbehave, so if the failed version added a migration, follow "Restore a snapshot" (it stops and starts Roundtrip itself) before starting the previous version. Pick the snapshot by the time in its name: the one from just before the first failed deploy, since a retried deploy snapshots the already changed database.

A deploy that finds Roundtrip not running (usually because the last deploy failed) leaves `roundtrip.previous` as it is and prunes no snapshots, so retries cannot push out the last good binary or snapshot. "Running" is not proof the version works, though: one that runs but does not answer still counts as running.

## Restore a snapshot

Anything changed after the snapshot was taken is lost, so check the time in its name first. On the Pi:

```bash
sudo ls -l /var/lib/roundtrip/snapshots/deploy /var/lib/roundtrip/snapshots/weekly
snap=/var/lib/roundtrip/snapshots/deploy/roundtrip-<time>.db   # the one to restore

sudo systemctl stop roundtrip

# Keep the current data aside, in case the restore was a mistake.
sudo -u roundtrip sqlite3 /var/lib/roundtrip/roundtrip.db ".backup '/var/lib/roundtrip/before-restore.db'"

# The -wal and -shm files belong to the current database; left beside the
# restored one they can damage it.
sudo rm -f /var/lib/roundtrip/roundtrip.db-wal /var/lib/roundtrip/roundtrip.db-shm
sudo install -o roundtrip -g roundtrip -m 640 "$snap" /var/lib/roundtrip/roundtrip.db

sudo systemctl reset-failed roundtrip
sudo systemctl start roundtrip
```

Open Roundtrip on the phone and check the trips. When all is well, `sudo rm /var/lib/roundtrip/before-restore.db`.

## Checking it is private

From a phone on mobile data, Wi-Fi off:

- `http://<home's public address>:8090` and `https://tiumo.fi:8090` must not load.
- `https://tiumo.fi` still shows go-tiimit.

IPv6 needs no port forwarding, so the router's forwarding list does not cover it. Check on the Pi:

```bash
ip -6 addr show scope global
```

- No output: the Pi has no internet IPv6 address, and nothing on it can be reached over IPv6 from outside.
- An address: check that the router's IPv6 firewall is on (on ASUS routers: IPv6 settings, "Enable IPv6 Firewall"). Without it, SSH (port 22) would be reachable from the internet, since the Pi's firewall allows 22 from anywhere. Port 8090 stays closed either way: its firewall rule covers the home's IPv4 network only.

What keeps it private: the router forwards only ports 80 and 443 to the Pi, the Pi's firewall allows 8090 from `192.168.50.0/24` only, and nginx has no route to port 8090. Adding an nginx route to Roundtrip before it has a login would undo all of this.
