<div align="center">

# ☕ lsawake

### *What is stopping your computer from sleeping?*

![Version](https://img.shields.io/badge/version-1.0.0-blue)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey)
![License](https://img.shields.io/badge/license-MIT-green)
![Go](https://img.shields.io/badge/built%20with-Go-00ADD8)
[![Download](https://img.shields.io/badge/%E2%AC%87%EF%B8%8F%20Download-latest%20release-brightgreen)](https://github.com/007Style/lsawake/releases/latest)

**Your Mac is exhausted. Something won't let it sleep. Let's find the culprit. 🕵️**

</div>

---

## ✨ What is lsawake?

`lsawake` answers the question everybody eventually asks: **"why won't my computer go to sleep?"** It lists every process holding a sleep assertion, how long it has held it, and the reason it gave — and it can also run as a quiet check in scripts.

- Shows **which process**, for **how long**, and **why** — not just "something"
- Separates real blockers (**SYSTEM**, **DISPLAY**) from normal OS bookkeeping
- `-q` quiet mode with an exit status for scripts and cron
- macOS: `-l HOURS` replays recent assertion create/release events
- One static binary per platform. No runtime, no dependencies

---

## 🖥️ Platform support

| Platform | Support | Notes |
|---|---|---|
| macOS | ✅ Full | pmset -g assertions, plus assertion history via pmset -g log |
| Linux | 🟡 Partial | systemd-inhibit --list (needs systemd); no hold duration is available |
| Windows | 🟡 Partial | powercfg /requests (needs an elevated prompt); no PID or duration is available |

> Honest status: each build is cross-compiled for all six targets (macOS / Linux / Windows × amd64 / arm64), but it is **only run live on the platform marked as tested** in the release notes. Platforms marked Partial/n/a say so at runtime instead of failing mysteriously.

## 🎭 When you would reach for it

| Situation | What happens |
|---|---|
| 😤 The lid is closed, the fans are spinning, and the battery is at 40%. | `lsawake` points at the process holding the pillow over your Mac's face. |
| 📞 Teams said the call ended an hour ago. | `lsawake` shows the call assertion is still there — and for how long. |
| 🤖 You run overnight jobs. | `lsawake -q` returns a plain exit code, so a script can wait until nothing is holding the machine awake. |

---

## ⚡ Install

**Download** a prebuilt binary from the [latest release](https://github.com/007Style/lsawake/releases/latest) — no runtime required:

| Platform | File |
|---|---|
| macOS (Apple Silicon) | `lsawake-1.0.0-darwin-arm64.tar.gz` |
| macOS (Intel) | `lsawake-1.0.0-darwin-amd64.tar.gz` |
| Linux (x86-64) | `lsawake-1.0.0-linux-amd64.tar.gz` |
| Linux (ARM64) | `lsawake-1.0.0-linux-arm64.tar.gz` |
| Windows (x86-64) | `lsawake-1.0.0-windows-amd64.zip` |
| Windows (ARM64) | `lsawake-1.0.0-windows-arm64.zip` |

```sh
# macOS / Linux example
tar -xzf lsawake-1.0.0-darwin-arm64.tar.gz
sudo mv lsawake-1.0.0-darwin-arm64/lsawake /usr/local/bin/
```

**Or build from source** (Go 1.21+):

```sh
git clone https://github.com/007Style/lsawake.git
cd lsawake && go build -o lsawake .
```

Verify downloads against `SHA256SUMS.txt` in the release.

---

## 🛠️ Usage

```
lsawake [-a] [-q] [-l HOURS]
```

| Flag | Description |
|---|---|
| `-a` | Show every assertion, including informational ones |
| `-q` | Quiet: print nothing, exit 1 if sleep is being prevented |
| `-l HOURS` | macOS only: assertion create/release events from the last N hours |
| `-V / -h` | Version / help |

---

## 📋 Examples

**Why won't my Mac sleep?**

```sh
lsawake
```
```
BLOCKS    PID  PROCESS     HELD      REASON
DISPLAY  2325  MSTeams     00:31:02  Microsoft Teams Call in progress
SYSTEM    780  coreaudiod  00:31:03  ...Yeti X...context.preventuseridlesleep
SYSTEM   2325  MSTeams     00:31:02  Microsoft Teams Call in progress

! 3 process(es) preventing sleep
```

**Use it in a script**

```sh
lsawake -q && echo "safe to sleep" || echo "something is holding it awake"
```

**What happened in the last 2 hours? (macOS)**

```sh
lsawake -l 2
```
```
TIME      PID  PROCESS   EVENT     TYPE                         REASON
12:57:52  2325 MSTeams   created   NoDisplaySleepAssertion      Microsoft Teams Call in progress
```

---

## 🔍 How it works

```
lsawake
  │
  ├─ macOS    pmset -g assertions        → parse 'pid N(name): [id] HH:MM:SS Type named: "why"'
  ├─ Linux    systemd-inhibit --list      → parse the column table by header offsets
  └─ Windows  powercfg /requests          → parse the SYSTEM / DISPLAY / AWAYMODE sections
        │
        ▼
  classify → SYSTEM | DISPLAY | info      (powerd 'display is on' and delay-locks are marked *)
        │
        ▼
  aligned table, colour on a terminal, plain when piped
```

---

## ⚠️ Limits (read these)

- **Live-tested on macOS only.** Linux and Windows parsers are tested against fixtures of the documented command output, not a real Linux or Windows machine.
- Windows: `powercfg /requests` needs an **administrator** prompt and reports no PID or hold time.
- Linux: requires `systemd`; hold time is not exposed by `systemd-inhibit`.
- Entries marked with `*` (for example powerd's "display is on" hold) are normal and not counted as blockers.

---

## 🧪 Testing

```sh
go vet ./...
go test ./...      # parser tests run on fixtures — no special OS needed
go build -o lsawake .
./lsawake -h
```

---

## 📁 Project structure

```
lsawake/
├── main.go          ← the tool
├── common.go        ← shared helpers (tables, colour, exec)
├── main_test.go     ← parser tests
├── build.sh         ← cross-compile + package for 6 targets
├── LICENSE          ← MIT
└── README.md        ← you are here
```

---

## 🎉 Fun fact

The built-in `caffeinate` command works by creating exactly the kind of assertion `lsawake` lists. Try it: run `caffeinate -t 60 &`, then `lsawake` — you will watch `caffeinate` show up as the culprit, with its own reason attached. (That is how this tool was tested.)

---

## 🔗 See also

| Tool | What it does |
|---|---|
| [`lsports`](https://github.com/007Style/lsports) | List all open TCP and UDP ports with owning process |
| [`lsfd`](https://github.com/007Style/lsfd) | List open files and file descriptors per process |
| [`lsenv`](https://github.com/007Style/lsenv) | Inspect and diff process environments |
| [`lsdns`](https://github.com/007Style/lsdns) | See which processes are doing DNS lookups |

---

## 📄 License

MIT © 2026 Daneyand. See [LICENSE](LICENSE).

---

<div align="center">

> *From the minds of IBM Bob & Daneyand*

</div>
