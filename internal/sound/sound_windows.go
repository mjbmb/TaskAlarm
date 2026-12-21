//go:build windows

package sound

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	sndSync      = 0x0000
	sndNoDefault = 0x0002
	sndMemory    = 0x0004
)

var (
	winmm          = syscall.NewLazyDLL("winmm.dll")
	procPlaySoundW = winmm.NewProc("PlaySoundW")
)

func playMemoryWAV(wav []byte) {
	if len(wav) == 0 {
		return
	}
	_, _, _ = procPlaySoundW.Call(
		uintptr(unsafe.Pointer(&wav[0])),
		0,
		uintptr(sndMemory|sndNoDefault|sndSync),
	)
	runtime.KeepAlive(wav)
}

func playReminder() {
	playMemoryWAV(reminderWAV())
}

func playAlarmOnce(_ <-chan struct{}) {
	playMemoryWAV(alarmWAV())
}

func stopPlatformAlarm() {
	_, _, _ = procPlaySoundW.Call(0, 0, 0)
}

func notifyPlatform(title, body string, urgent bool) {
	go func() {
		cmd := exec.Command(
			"powershell.exe",
			"-NoProfile",
			"-NonInteractive",
			"-WindowStyle", "Hidden",
			"-Command", windowsToastScript(urgent),
		)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		cmd.Env = append(os.Environ(),
			"TASKALARM_TITLE="+title,
			"TASKALARM_BODY="+body,
		)
		_ = cmd.Run()
	}()
}
