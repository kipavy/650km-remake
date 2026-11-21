# 650km remake

Go remake of the French browser game 650km, kept as a private preservation project.

**This repository is private and must stay private.** It contains material (assets, texts, archived pages) that the game's creator authorised only for archival purposes; do not publish or redistribute it.

## Layout

- `assets/` files served as-is (`/media/7/...`, `/ruffle/...`, `/javascript/...`, `/favicon.ico`, `/wiki-img/`)
- `sources/` archive of the original site, wiki, decompiled client, Wayback captures, scrapers (`ARCHIVE.md` describes the archive)
- `scripts/` setup and import scripts
- `deploy/` Linux build script, systemd unit, LXC deployment guide (`DEPLOY.md`)
- `.tools/` portable toolchain (gitignored)

## Commands

Git Bash on Windows; nothing is installed system-wide.

```sh
bash scripts/setup-go.sh                      # portable Go into .tools/go (idempotent)
bash scripts/import-archive.sh <archiveDir>   # copy the archive into assets/ and sources/
GO=.tools/go/bin/go; $GO version
```

## Deployment

`bash deploy/build.sh` builds the static Linux binary; see `deploy/DEPLOY.md` (French) for the Proxmox LXC guide.
