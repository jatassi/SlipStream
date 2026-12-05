# Installing SlipStream

Every release on the [releases page](https://github.com/jatassi/SlipStream/releases) carries a package for each system below. Each package holds the same SlipStream program, with ffmpeg, ffprobe and dovi_tool beside it, so conversions work with no internet connection. Converting Dolby Vision Profile 7 also needs mkvmerge from MKVToolNix, which no package holds: install it as each system below says. A Node without it makes every other conversion, and its Converting section says how to install it. The Node finds it within seconds of the install, with no restart.

The first time SlipStream starts, it is Unclaimed. The setup page asks for the Setup code that the Node prints at start. A desktop launch opens the setup page with the code already filled in.

## Supported systems

| System | Oldest supported | Packages |
|---|---|---|
| Windows | Windows 10, 64-bit x86 | `SlipStream-<v>-windows-amd64.msi`, `SlipStream-<v>-windows-amd64.zip` |
| macOS | macOS 13.0 on Apple silicon | `SlipStream-<v>-darwin-arm64.dmg` |
| Linux | glibc 2.28 and kernel 4.18, x86-64 or arm64 | `slipstream_<v>_<arch>.deb`, `slipstream-<v>-1.<arch>.rpm`, `slipstream-<v>-linux-<arch>.tar.gz`, `SlipStream-<v>-x86_64.AppImage` |
| Docker | Linux amd64 or arm64 | `ghcr.io/jatassi/slipstream` |

The MSI, the deb and the rpm refuse an older system and name the minimum. The tarball and the AppImage have no installer, so SlipStream logs a warning at start instead.

Each Node keeps its database, settings and logs in one data dir. Removing or uninstalling a package never deletes it.

## Windows

### Installer (MSI)

1. Download `SlipStream-<v>-windows-amd64.msi` and open it. It installs for your account alone and never asks for an administrator.
2. If Windows shows **Windows protected your PC**, choose **More info**, then **Run anyway**. Windows shows this prompt because the release is not yet code-signed.
3. Keep **Launch SlipStream** ticked on the last page. SlipStream appears in the tray, and your browser opens at the setup page.

The installer puts SlipStream in `%LOCALAPPDATA%\Programs\SlipStream` and adds that folder to your PATH. It adds a Start menu entry, and a Desktop shortcut only if you tick it. SlipStream starts when you sign in. To stop that, untick **Start at login** in the tray menu; upgrades keep that choice.

Your data lives in `%LOCALAPPDATA%\SlipStream2`, which never overlaps SlipStream v1's folder. Uninstalling from **Settings > Apps** removes the program, its shortcuts and its sign-in entry, and keeps that folder.

To convert Dolby Vision Profile 7, install MKVToolNix from [its downloads page](https://mkvtoolnix.download/downloads.html) into its default folder.

Host commands such as `slipstream join`, `slipstream status` and `slipstream stop` work in cmd and PowerShell, in any new terminal. [Host commands](#host-commands) lists them.

### Portable ZIP

Extract `SlipStream-<v>-windows-amd64.zip` into any folder you can write to, then open `slipstream-app.exe` in the `SlipStream` folder. Data lives in the `data` folder beside it. The ZIP never starts SlipStream at sign-in by itself.

## macOS

1. Open `SlipStream-<v>-darwin-arm64.dmg` and drag **SlipStream** into **Applications**.
2. Open SlipStream from Applications. macOS refuses the first time, because the app is not notarized. Choose **Done**, not **Move to Trash**.
3. Open **System Settings > Privacy & Security**. Scroll to **Security**, where macOS names SlipStream as blocked, and choose **Open Anyway**. Confirm with your password, then choose **Open Anyway** once more in the dialog that follows.

   > **Screenshot placeholder:** System Settings > Privacy & Security, with the "SlipStream was blocked to protect your Mac" line and its **Open Anyway** button highlighted. Add it as `docs/images/macos-open-anyway.png`.

4. SlipStream appears in the menu bar, with no Dock icon, and your browser opens at the setup page.

macOS asks only once per installed copy. SlipStream starts at login after its first launch; untick **Start at login** in its menu to stop that. Data lives in `~/Library/Application Support/SlipStream2`.

To convert Dolby Vision Profile 7, install MKVToolNix from [its downloads page](https://mkvtoolnix.download/downloads.html) and drag it into **Applications**.

## Linux

### Debian, Ubuntu (deb)

```sh
sudo apt install ./slipstream_<v>_amd64.deb
```

### Fedora, RHEL, Rocky, Alma (rpm)

```sh
sudo dnf install ./slipstream-<v>-1.x86_64.rpm
```

Use the arm64 or aarch64 file on an arm64 machine.

Either package creates a `slipstream` system user in the `render` and `video` groups, and starts the `slipstream` service, which is enabled at boot. Its data lives in `/var/lib/slipstream`.

The Setup code and the setup page's URL are in the service's log:

```sh
sudo journalctl -u slipstream
```

Open that URL from any machine's browser, with `localhost` replaced by this machine's address.

Run host commands as the service user, so the files they write stay readable by the service:

```sh
sudo -u slipstream slipstream join <code>
sudo -u slipstream slipstream status
sudo -u slipstream slipstream admin reset <email>
```

`admin reset` prints a Reset link for the Account with that email, for when no Admin can sign in. It works whether SlipStream is running or stopped.

SlipStream refuses a host command run as another user and prints this hint.

Removing the package (`sudo apt remove slipstream` or `sudo dnf remove slipstream`) stops the service and keeps `/var/lib/slipstream`. Purging keeps it too.

### MKVToolNix

To convert Dolby Vision Profile 7, SlipStream runs mkvmerge from the distro's `mkvtoolnix` package. The deb depends on it, the rpm recommends it, and the Docker image holds it. With the tarball or the AppImage, or when the rpm's repositories lack it, install it yourself:

```sh
sudo apt install mkvtoolnix   # or: sudo dnf install mkvtoolnix
```

### Without root: tarball

The tarball suits a seedbox, or any machine where you cannot install packages:

```sh
tar -xzf slipstream-<v>-linux-amd64.tar.gz
cd slipstream-<v>
./slipstream join <code>
./slipstream service install --user
```

`service install --user` writes a `systemctl --user` unit, starts it, and turns on lingering, so the Node keeps running after you log out. It prints `slipstream service running (PID n) on <dir>` once the Node is up. Running it again changes nothing. Data lives in `~/.local/share/slipstream2`, or under `$XDG_DATA_HOME` when you set it.

To leave, run `./slipstream service uninstall --user`. It stops and removes the unit, and leaves lingering on.

### Desktop: AppImage

```sh
chmod +x SlipStream-<v>-x86_64.AppImage
./SlipStream-<v>-x86_64.AppImage
```

Double-clicking the file does the same, and opens your browser at the setup page. The AppImage mounts itself through FUSE. If it refuses to start, install `fuse3` (or `libfuse2` on older distributions). Linux has no tray icon.

To run it as a service, run `./SlipStream-<v>-x86_64.AppImage service install --user`. The unit starts the AppImage from where it sits, so move it to its final place, such as `~/Applications`, first.

## Docker

```sh
docker run -d --name slipstream \
  -e PUID=1000 -e PGID=1000 \
  -p 8484:8484 -p 8485:8485 \
  -v /srv/slipstream/config:/config \
  -v /srv/media:/data \
  --device /dev/dri \
  ghcr.io/jatassi/slipstream:latest
```

- `/config` holds the Node's data dir. `/data` is where your media lives.
- `PUID` and `PGID` set the user and group the Node runs as. Both default to 1000.
- Port 8484 serves the web UI. Port 8485 is where other Nodes reach this one.
- The image tries only its configured web port, so the port inside the container always matches your `-p` mapping. If that port is taken, the Node exits and names it. Other installs try the next 9 ports first. `http.ports_to_try` sets how many ports a Node tries.
- `--device /dev/dri` gives the container hardware transcoding. The entrypoint joins the group that owns each render device. Leave the line out on a machine with no GPU.
- `docker logs slipstream` shows the Setup code and the setup page's URL.

Run host commands as your `PUID`, so `/config` keeps its owner:

```sh
docker exec -u 1000 slipstream slipstream join <code>
docker exec -u 1000 slipstream slipstream admin reset <email>
```

SlipStream refuses a `docker exec` run as root and prints this form.

To make a new container a Worker, add `-e SLIPSTREAM_JOIN_CODE=<code>` to its first `docker run`. If it can't reach the Controller, `docker logs` prints its Node address every minute while it waits.

Tags:

| Tag | Follows |
|---|---|
| `X.Y.Z` | one release, never moved |
| `X.Y`, `X` | the newest release in that line |
| `latest` | the newest release |
| `beta` | the newest pre-release |

The image never updates itself. Pull a newer tag and recreate the container.

## Relay Node on a VPS

When your home can't accept connections from the internet, a Relay Node on a rented VPS accepts them and forwards each one home ([ADR 0035](adr/0035-the-controller-ends-relayed-tls-with-its-own-certificate-and-a-relay-move-keeps-both-relays-forwarding.md)). **Set up a Relay Node** in Remote access walks through it and fills in your Controller's version and a fresh Join Code. The VPS needs:

- Linux on x86-64 or arm64.
- A public IPv4 address. An IPv6 address is optional.
- Inbound TCP on port 443, port 8485 and each public port you relay, open in the provider's firewall. Port 8484 can stay closed, because players reach SlipStream on 443.

Check how much traffic your plan includes. Each relayed stream crosses the VPS in both directions, so a 20 Mbit/s stream is about 9 GB an hour each way.

Install the deb or the rpm and join, as in [Linux](#linux):

```sh
sudo apt install ./slipstream_<v>_amd64.deb
sudo -u slipstream slipstream join <code>
```

The deb and rpm service may bind port 443. The tarball and the AppImage run as a user service, which can't use ports below 1024, so Relaying refuses them.

Or run the Docker image with host networking:

```sh
docker run -d --name slipstream \
  --network host \
  -v /srv/slipstream/config:/config \
  -e SLIPSTREAM_JOIN_CODE=<code> \
  ghcr.io/jatassi/slipstream:<v>
```

- `--network host` puts the container on the VPS's own network. Each viewer's address arrives unchanged over IPv4 and IPv6, and a new public port needs no new container or `-p` line.
- The entrypoint gives the `PUID` user the capability to bind port 443. Don't pass `--user`. It skips the entrypoint's setup, and the Node then can't bind 443.
- Relaying refuses a container on Docker's default bridge network, because Docker's port publishing hides each viewer's address. Start the container with `--network host` and choose **Check now**.
- Docker Desktop on macOS and Windows can't run a Relay Node, since its host networking doesn't reach the machine's own network.
- After the Controller updates, pull the same version and recreate the container. Until then the Relay Node keeps forwarding what it forwarded before, and a port you add waits for the update.

## Updates

The Controller checks GitHub for new versions every 24 hours and installs each one in the Maintenance window once it has been public for 24 hours. **Settings > System > Updates** sets how, with **Install updates**, **Versions to install**, **Wait before installing a new version** and **Check for updates every**. **Update now** there installs the newest version at once.

Every release carries a signed `manifest.json` that lists each program file with its SHA-256. A Node installs only files that a key built into SlipStream signed. The Controller downloads the files for every system its Workers run, and each Worker gets them from the Controller, never from GitHub. Each Worker then updates to the Controller's version by itself.

An update finishes the running jobs, starts nothing new, replaces the program files, and restarts. The new version then runs a start-up check. On the Controller it first takes a Backup, then migrates the database. If the check fails twice, SlipStream puts the old version back and restores that Backup, and the next Maintenance window skips that version. **Roll back** in Settings > System > Updates goes back to the version before the last update, with the Backup taken before it. Everything since that Backup is lost.

How each install updates:

| Install | What the update replaces |
|---|---|
| Windows installer (MSI) and portable ZIP | The changed files in the program folder. The old ones stay beside them as `.old` until the update passes. |
| macOS | The whole `SlipStream.app`. SlipStream updates itself only from a folder it can write to, such as Applications, and not from the disk image. |
| Linux deb and rpm | The copy of the program in `/var/lib/slipstream/bin`, which the service runs. |
| Linux tarball | The changed files in the folder you extracted. |
| AppImage | The `.AppImage` file itself, so keep it in a folder your user can write to. |
| Docker | Nothing. Pull the new tag and recreate the container. Settings > System > Updates shows the command. |

The deb and the rpm install the program in `/usr/lib/slipstream`, and the service starts it with `slipstream launch run`. At each start the launcher copies a newly installed package into `/var/lib/slipstream/bin`, then runs that copy. An `apt upgrade` or `dnf upgrade` therefore takes effect at the next start. A package older than the running copy is kept aside, and the service log says so once. Host commands through `/usr/bin/slipstream` run the copy too, so run them as the service user:

```sh
sudo -u slipstream slipstream update now --version <v>
sudo -u slipstream slipstream update rollback
```

`slipstream update rollback` also works with SlipStream stopped. It prints what the rollback restores and loses, asks you to type the version, puts the old program files back and exits. The next start restores the Backup. A Worker refuses it, because each Worker follows the Controller.

## Backups

The Controller keeps its Backups in the Backups folder, `backups` inside its data dir unless its Node setting `backups.folder` names another:

| Install | Backups folder |
|---|---|
| Windows installer (MSI) | `%LOCALAPPDATA%\SlipStream2\backups` |
| Windows portable ZIP | `data\backups` beside `slipstream-app.exe` |
| macOS | `~/Library/Application Support/SlipStream2/backups` |
| Linux deb or rpm | `/var/lib/slipstream/backups` |
| Linux tarball or AppImage | `~/.local/share/slipstream2/backups` |
| Docker | `/config/backups`, so `/srv/slipstream/config/backups` on the host in the example above |

A Backup opens only with its passphrase, ten words that Settings > Backups shows after you confirm your PIN. Keep the passphrase, or the recovery sheet, somewhere other than the Controller.

A Backup destination keeps a copy of every Backup in a folder on another Node, under the Backup's own name. If the Controller's machine is lost, copy the newest Backup from that folder to the new machine. For a destination on a Linux Worker:

```sh
scp seedbox:/srv/backups/slipstream-20261121T020000Z-2.1.0-scheduled-ab12.tar.zst.age .
```

There are three ways to restore a Backup onto a new install:

- **The setup page.** On a new Node, enter the Setup code, choose **Restore a Backup** and upload the file. The setup page takes an upload only, never a path on the machine. A new Node has no Admin yet, so the Setup code is all that guards that page, and a path typed there could read any file the Node can.
- **`slipstream restore`.** Run `slipstream restore --passphrase-file <file> <backup>` on the new machine. With no Node running it prepares the restore, and the next start finishes it. With a Node running, that Node restarts to finish it.
- **Docker.** Put the Backup and a file holding its passphrase in `/config`, and add these to the container's first `docker run`:

  ```sh
  -e SLIPSTREAM_RESTORE=/config/<backup> \
  -e SLIPSTREAM_RESTORE_PASSPHRASE_FILE=/config/passphrase \
  -e SLIPSTREAM_RESTORE_OLD_CONTROLLER_OFF=1 \
  ```

  The container restores the Backup in that same start. No variable takes the passphrase itself, since `docker inspect` shows every variable. A data dir that a Node has already set up ignores these variables and logs why. Delete the passphrase file once the Node is up.

A Backup of another machine restores only once you confirm that the old Controller stays off: `--old-controller-off` on the command line, `SLIPSTREAM_RESTORE_OLD_CONTROLLER_OFF=1` in Docker, or the check box on the setup page. If the old Controller starts again, it pauses every torrent and shows that it was replaced, and offers to wipe it and join it to the new Controller as a Worker.

## Host commands

Host commands act on the Node whose data dir is `--data-dir`, else `SLIPSTREAM_DATA_DIR`, else the install's default. Run them as the user the sections above name for each install.

| Command | What it does |
|---|---|
| `slipstream status` | Prints the running Node's status as JSON. While the Node starts, `phase` is `starting`, `backing up`, `migrating` or `restoring`, and `claim` and `url` appear once it is `ready`. During an update, `update` holds its stage and its versions. On a Controller, `update` also names the version Update now installs. |
| `slipstream stop` | Stops the Node and waits until it releases its data dir. |
| `slipstream restart` | Restarts the Node and prints its web address once it answers again. |
| `slipstream config` | Prints the resolved configuration as JSON. |
| `slipstream config set <key> <value>` | Saves a Node setting, such as `log.level`, in `config.yaml`. |
| `slipstream config unset <key>` | Removes a Node setting from `config.yaml`, so its default applies. |
| `slipstream join [--node-port <port>] <code>` | Joins an Unclaimed Node, stopped or running, to the Controller a Join Code names, and prints the Controller and the name it joined as. `--node-port` first saves `link.listen` at that port in `config.yaml`. |
| `slipstream backup` | Takes a Backup on the running Controller, checks that it opens, and prints its size and path. |
| `slipstream restore [--passphrase-file <file>] [--old-controller-off] [--remove <node>]... <backup>` | Restores a Backup. With no Node running it prepares the restore for the next start; with one running, that Node restarts to finish it. Without `--passphrase-file` it asks for the passphrase. A Backup of another machine needs `--old-controller-off`, and each `--remove` leaves out a Node the Backup lists. |
| `slipstream update now --version <v>` | Installs version `<v>` on the running Controller, as Update now does. |
| `slipstream update rollback [--version <v>]` | Rolls the Controller back to the version before the last update, running or stopped. Without `--version` it asks you to type the version. |
| `slipstream node-address` | Prints the Node address, `SLN1-…`, that a Controller dials this Node at. |
| `slipstream admin reset [--address <origin>] <email>` | Prints a Reset link for the Account with that email and ends its sessions. `--address` sets the address links use when none is set. |
| `slipstream service install --user` | Runs the Node as a `systemctl --user` service, for a tarball or AppImage install. `service uninstall --user` removes it. |
| `slipstream version` | Prints the build stamp. |
| `slipstream notices` | Prints the third-party notices. |

A Node that can't reach the Controller a Join Code names prints its Node address and waits up to 10 minutes. Paste the address into the Add a Node dialog on the Controller, which then dials this Node and keeps dialing it. Forward the port `--node-port` sets to this machine, or the Controller can't reach it either. Ctrl-C stops the wait.

A running Node binds its link port only at start. If you give it a `--node-port` other than the port it listens on, `join` saves the port and stops. Restart the Node, then run `join` again.

When a Worker that the Controller dials moves to another address, run `slipstream node-address` on it. On the Controller, open the Node's Overview, choose **Change** beside **Reached by**, and paste the address.

`config set` and `config unset` print the key's value as the Node now resolves it. A running Node applies a live setting, such as `log.level`, at once. A setting such as `http.listen` waits for a restart, and the line ends `, applies after restart`. A setting an environment variable sets is refused.
