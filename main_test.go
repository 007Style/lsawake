package main

import (
	"fmt"
	"strings"
	"testing"
)

const macFixture = `Assertion status system-wide:
   PreventUserIdleSystemSleep     1
Listed by owning process:
   pid 607(WindowServer): [0x0022e5a6000991c2] 00:00:00 UserIsActive named: "com.apple.iohideventsystem.queue.tickle"
	Timeout will fire in 7200 secs Action=TimeoutActionRelease
   pid 548(powerd): [0x0022e5a7000191c5] 01:59:15 PreventUserIdleSystemSleep named: "Powerd - Prevent sleep while display is on"
   pid 2325(MSTeams): [0x002301ce00019751] 00:05:28 NoIdleSleepAssertion named: "Microsoft Teams Call in progress"
   pid 99(caffeinate): [0x1] 00:00:10 NoDisplaySleepAssertion named: "caffeinate command-line tool"
`

func TestParseMac(t *testing.T) {
	b := parseMac(macFixture)
	if len(b) != 4 {
		t.Fatalf("want 4 assertions, got %d", len(b))
	}
	if b[0].Kind != "other" || b[1].Kind != "system" || !b[1].Kernel {
		t.Errorf("classification wrong: %+v %+v", b[0], b[1])
	}
	if b[2].Proc != "MSTeams" || b[2].Kind != "system" || b[2].Kernel {
		t.Errorf("teams wrong: %+v", b[2])
	}
	if b[3].Kind != "display" || b[3].PID != "99" {
		t.Errorf("caffeinate wrong: %+v", b[3])
	}
}

func systemdFixture() string {
	row := func(a ...string) string {
		w := []int{19, 4, 5, 5, 15, 6, 44, 5}
		out := ""
		for i, c := range a {
			out += fmt.Sprintf("%-*s ", w[i], c)
		}
		return strings.TrimRight(out, " ") + "\n"
	}
	return row("WHO", "UID", "USER", "PID", "COMM", "WHAT", "WHY", "MODE") +
		row("NetworkManager", "0", "root", "812", "NetworkManager", "sleep", "NetworkManager needs to turn off networks", "delay") +
		row("Firefox", "1000", "me", "4411", "firefox", "idle", "Playing video", "block") +
		row("GNOME Shell", "1000", "me", "2001", "gnome-shell", "sleep", "GNOME needs to lock the screen", "delay") +
		"\n3 inhibitors listed.\n"
}

func TestParseSystemd(t *testing.T) {
	b := parseSystemdInhibit(systemdFixture())
	if len(b) != 3 {
		t.Fatalf("want 3, got %d: %+v", len(b), b)
	}
	if b[0].Proc != "NetworkManager" || !b[0].Kernel {
		t.Errorf("delay lock should be benign: %+v", b[0])
	}
	if b[1].Proc != "firefox" || b[1].Kernel || b[1].Kind != "system" || b[1].PID != "4411" {
		t.Errorf("firefox wrong: %+v", b[1])
	}
}

const powercfgFixture = "DISPLAY:\r\nNone.\r\n\r\nSYSTEM:\r\n[PROCESS] \\Device\\HarddiskVolume3\\Program Files\\Google\\Chrome\\chrome.exe\r\nPlaying audio\r\n\r\nAWAYMODE:\r\nNone.\r\n\r\nEXECUTION:\r\n[DRIVER] Realtek Audio\r\nAn audio stream is currently in use.\r\n"

func TestParsePowercfg(t *testing.T) {
	b := parsePowercfg(powercfgFixture)
	if len(b) != 2 {
		t.Fatalf("want 2, got %d: %+v", len(b), b)
	}
	if b[0].Proc != "chrome.exe" || b[0].Kind != "system" {
		t.Errorf("chrome wrong: %+v", b[0])
	}
	if b[1].Kind != "other" || b[1].Proc != "Realtek Audio" {
		t.Errorf("driver wrong: %+v", b[1])
	}
}
