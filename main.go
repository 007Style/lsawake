package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

const version = "1.0.0"

var toolName = "lsawake"

// ═══ MODEL ═══

type blocker struct {
	Kind   string // "system" | "display" | "other"
	PID    string
	Proc   string
	Age    string
	Reason string
	Kernel bool // benign / informational
}

var (
	all   = flag.Bool("a", false, "show every assertion, including informational ones")
	quiet = flag.Bool("q", false, "no output; exit 1 if something is preventing sleep")
	hist  = flag.Int("l", 0, "macOS: show assertion create/release events from the last `N` hours")
)

const help = `USAGE
    lsawake [-a] [-q] [-l HOURS]

Shows what is preventing your computer from sleeping right now, which
process asked for it, how long ago, and why.

OPTIONS
    -a          Show every assertion, including informational ones
    -q          Quiet: print nothing, exit 1 if sleep is being prevented
    -l HOURS    macOS only: recent assertion create/release events
    -V          Show version
    -h          Show this help

PLATFORMS
    macOS    pmset -g assertions            (built in)
    Linux    systemd-inhibit --list         (systemd)
    Windows  powercfg /requests             (run from an elevated prompt)

EXIT STATUS
    0 nothing prevents sleep (or -q not used), 1 sleep is prevented (-q), 2 error

EXAMPLES
    lsawake
    lsawake -a
    lsawake -q && echo "free to sleep"
    lsawake -l 2`

// ═══ MACOS ═══

var macLine = regexp.MustCompile(`^\s*pid (\d+)\((.*?)\): \[(0x[0-9a-fA-F]+)\] (\d+:\d+:\d+) (\w+) named: "(.*)"`)

func classifyMac(typ string) string {
	switch typ {
	case "PreventUserIdleSystemSleep", "PreventSystemSleep", "NoIdleSleepAssertion", "NoIdleSleep":
		return "system"
	case "PreventUserIdleDisplaySleep", "NoDisplaySleepAssertion", "NoDisplaySleep":
		return "display"
	}
	return "other"
}

func parseMac(out string) []blocker {
	var res []blocker
	for _, ln := range strings.Split(out, "\n") {
		m := macLine.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		b := blocker{Kind: classifyMac(m[5]), PID: m[1], Proc: m[2], Age: m[4], Reason: m[6]}
		if m[5] != "" && b.Kind == "other" {
			b.Reason = m[5] + ": " + b.Reason
		}
		// powerd holds this whenever the display is on — normal, not a real blocker
		if m[2] == "powerd" && strings.Contains(m[6], "while display is on") {
			b.Kernel = true
		}
		res = append(res, b)
	}
	return res
}

func collectMac() []blocker {
	out, err := run(10*time.Second, "pmset", "-g", "assertions")
	if err != nil {
		die("%v", err)
	}
	return parseMac(out)
}

var macEvt = regexp.MustCompile(`^(\d{4}-\d\d-\d\d \d\d:\d\d:\d\d) \S+\s+Assertions\s+PID (\d+)\((.*?)\) (Created|Released) (\w+) "(.*?)"`)

func macHistory(hours int) {
	out, err := run(60*time.Second, "pmset", "-g", "log")
	if err != nil {
		die("%v", err)
	}
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)
	var rows [][]string
	for _, ln := range strings.Split(out, "\n") {
		m := macEvt.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		t, err := time.ParseInLocation("2006-01-02 15:04:05", m[1], time.Local)
		if err != nil || t.Before(cutoff) || classifyMac(m[5]) == "other" {
			continue
		}
		ev := green("created")
		if m[4] == "Released" {
			ev = dim("released")
		}
		rows = append(rows, []string{m[1][11:], m[2], trunc(m[3], 24), ev, m[5], trunc(m[6], 60)})
	}
	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, toolName+": no sleep-assertion events in that window")
		return
	}
	table([]string{"TIME", "PID", "PROCESS", "EVENT", "TYPE", "REASON"}, rows, map[int]bool{1: true})
}

// ═══ LINUX ═══

func parseSystemdInhibit(out string) []blocker {
	lines := strings.Split(out, "\n")
	if len(lines) < 2 {
		return nil
	}
	hdr := lines[0]
	names := []string{"WHO", "UID", "USER", "PID", "COMM", "WHAT", "WHY", "MODE"}
	pos := make([]int, len(names))
	for i, n := range names {
		pos[i] = strings.Index(hdr, n)
		if pos[i] < 0 {
			return nil
		}
	}
	cell := func(row string, i int) string {
		s := pos[i]
		e := len(row)
		if i+1 < len(pos) {
			e = pos[i+1]
		}
		if s >= len(row) {
			return ""
		}
		if e > len(row) {
			e = len(row)
		}
		return strings.TrimSpace(row[s:e])
	}
	var res []blocker
	for _, row := range lines[1:] {
		if strings.TrimSpace(row) == "" || strings.HasSuffix(strings.TrimSpace(row), "inhibitors listed.") {
			continue
		}
		what := cell(row, 5)
		b := blocker{PID: cell(row, 3), Proc: cell(row, 4), Reason: cell(row, 6), Age: "-"}
		if b.Proc == "" {
			b.Proc = cell(row, 0)
		}
		mode := cell(row, 7)
		switch {
		case strings.Contains(what, "sleep") || strings.Contains(what, "idle"):
			b.Kind = "system"
		default:
			b.Kind = "other"
		}
		if mode == "delay" {
			b.Kernel = true // delay inhibitors only postpone sleep briefly
			b.Reason += " (delay lock)"
		}
		b.Reason = what + ": " + b.Reason
		res = append(res, b)
	}
	return res
}

func collectLinux() []blocker {
	if !have("systemd-inhibit") {
		die("systemd-inhibit not found (this tool needs systemd on Linux)")
	}
	out, err := run(10*time.Second, "systemd-inhibit", "--list", "--no-pager")
	if err != nil {
		die("%v", err)
	}
	return parseSystemdInhibit(out)
}

// ═══ WINDOWS ═══

var winHead = regexp.MustCompile(`^([A-Z]+):\s*$`)

func parsePowercfg(out string) []blocker {
	var res []blocker
	section := ""
	var cur *blocker
	flush := func() {
		if cur != nil {
			res = append(res, *cur)
			cur = nil
		}
	}
	for _, ln := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		t := strings.TrimSpace(ln)
		if m := winHead.FindStringSubmatch(t); m != nil {
			flush()
			section = m[1]
			continue
		}
		if t == "" || t == "None." {
			flush()
			continue
		}
		if strings.HasPrefix(t, "[") {
			flush()
			kind := "other"
			switch section {
			case "SYSTEM", "AWAYMODE":
				kind = "system"
			case "DISPLAY":
				kind = "display"
			}
			end := strings.Index(t, "]")
			name := strings.TrimSpace(t[end+1:])
			if i := strings.LastIndexAny(name, `\/`); i >= 0 {
				name = name[i+1:]
			}
			cur = &blocker{Kind: kind, PID: "-", Proc: name, Age: "-", Reason: strings.ToLower(section)}
			continue
		}
		if cur != nil {
			cur.Reason = cur.Reason + ": " + t
		}
	}
	flush()
	return res
}

func collectWindows() []blocker {
	out, err := run(15*time.Second, "powercfg", "/requests")
	if err != nil {
		die("%v (powercfg /requests needs an elevated prompt)", err)
	}
	return parsePowercfg(out)
}

// ═══ OUTPUT ═══

func main() {
	parse(help)

	if *hist > 0 {
		if runtime.GOOS != "darwin" {
			unsupported("-l")
		}
		macHistory(*hist)
		return
	}

	var bl []blocker
	switch runtime.GOOS {
	case "darwin":
		bl = collectMac()
	case "linux":
		bl = collectLinux()
	case "windows":
		bl = collectWindows()
	default:
		unsupported("this platform")
	}

	var show []blocker
	real := 0
	for _, b := range bl {
		if b.Kind != "other" && !b.Kernel {
			real++
		}
		if *all || (b.Kind != "other" && !b.Kernel) {
			show = append(show, b)
		}
	}
	sort.SliceStable(show, func(i, j int) bool { return show[i].Kind < show[j].Kind })

	if *quiet {
		if real > 0 {
			os.Exit(1)
		}
		return
	}
	if len(show) == 0 {
		fmt.Println(green("Nothing is preventing sleep."))
		return
	}
	rows := make([][]string, 0, len(show))
	for _, b := range show {
		k := b.Kind
		switch k {
		case "system":
			k = red("SYSTEM")
		case "display":
			k = yellow("DISPLAY")
		default:
			k = dim("info")
		}
		if b.Kernel && b.Kind != "other" {
			k = dim(strings.ToLower(b.Kind) + "*")
		}
		rows = append(rows, []string{k, b.PID, trunc(b.Proc, 28), b.Age, b.Reason})
	}
	table([]string{"BLOCKS", "PID", "PROCESS", "HELD", "REASON"}, rows, map[int]bool{1: true})
	if real > 0 {
		fmt.Fprintf(os.Stderr, "\n%s %d process(es) preventing sleep\n", red("!"), real)
	}
}
