//go:build !windows

package sound

import (
	"bytes"
	"os"
	"os/exec"
	"sync"
)

var (
	cmdMu    sync.Mutex
	alarmCmd *exec.Cmd
)

var reminderSounds = []string{
	"/usr/share/sounds/freedesktop/stereo/message-new-instant.oga",
	"/usr/share/sounds/freedesktop/stereo/message.oga",
	"/usr/share/sounds/freedesktop/stereo/bell.oga",
	"/usr/share/sounds/freedesktop/stereo/complete.oga",
}

var alarmSounds = []string{
	"/usr/share/sounds/freedesktop/stereo/alarm-clock-elapsed.oga",
	"/usr/share/sounds/freedesktop/stereo/dialog-warning.oga",
	"/usr/share/sounds/freedesktop/stereo/dialog-error.oga",
}

func setAlarmCmd(cmd *exec.Cmd) {
	cmdMu.Lock()
	alarmCmd = cmd
	cmdMu.Unlock()
}

func stopPlatformAlarm() {
	cmdMu.Lock()
	cmd := alarmCmd
	alarmCmd = nil
	cmdMu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func playWAVStdin(wav []byte, track bool) bool {
	cmd := exec.Command("aplay", "-q", "-")
	cmd.Stdin = bytes.NewReader(wav)
	if track {
		setAlarmCmd(cmd)
	}
	return cmd.Run() == nil
}

func playReminder() {
	for _, f := range reminderSounds {
		if _, err := os.Stat(f); err != nil {
			continue
		}
		if exec.Command("paplay", f).Run() == nil {
			return
		}
	}
	if playWAVStdin(reminderWAV(), false) {
		return
	}
	print("\007")
}

func playAlarmOnce(stop <-chan struct{}) {
	for _, f := range alarmSounds {
		if _, err := os.Stat(f); err != nil {
			continue
		}
		cmd := exec.Command("paplay", f)
		setAlarmCmd(cmd)
		if cmd.Run() == nil {
			return
		}
		// Nach StopAlarm nicht auf aplay zurückfallen: es spielt .oga als Rauschen [vault:D001]
		select {
		case <-stop:
			return
		default:
		}
		cmd2 := exec.Command("aplay", f)
		setAlarmCmd(cmd2)
		if cmd2.Run() == nil {
			return
		}
	}
	select {
	case <-stop:
		return
	default:
	}
	if playWAVStdin(alarmWAV(), true) {
		return
	}
	print("\007")
}

func notifyPlatform(title, body string, urgent bool) {
	if urgent {
		_ = exec.Command("notify-send", "--urgency=critical", "--expire-time=0", title, body).Run()
		return
	}
	_ = exec.Command("notify-send", "--urgency=normal", "--expire-time=8000", title, body).Run()
}
