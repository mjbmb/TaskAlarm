package sound

import (
	"encoding/binary"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBuiltInWAVsAreValidPCM(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"reminder", reminderWAV()},
		{"alarm", alarmWAV()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.data) <= 44 {
				t.Fatalf("WAV data too short: %d bytes", len(tc.data))
			}
			if string(tc.data[0:4]) != "RIFF" {
				t.Fatalf("missing RIFF header: %q", tc.data[0:4])
			}
			if string(tc.data[8:12]) != "WAVE" {
				t.Fatalf("missing WAVE marker: %q", tc.data[8:12])
			}
			if string(tc.data[12:16]) != "fmt " {
				t.Fatalf("missing fmt chunk: %q", tc.data[12:16])
			}
			if string(tc.data[36:40]) != "data" {
				t.Fatalf("missing data chunk: %q", tc.data[36:40])
			}

			riffSize := binary.LittleEndian.Uint32(tc.data[4:8])
			dataSize := binary.LittleEndian.Uint32(tc.data[40:44])
			if int(riffSize)+8 != len(tc.data) {
				t.Fatalf("RIFF size mismatch: header=%d total=%d", riffSize+8, len(tc.data))
			}
			if int(dataSize)+44 != len(tc.data) {
				t.Fatalf("data chunk size mismatch: header=%d actual=%d", dataSize, len(tc.data)-44)
			}

			nonZero := false
			for _, b := range tc.data[44:] {
				if b != 0 {
					nonZero = true
					break
				}
			}
			if !nonZero {
				t.Fatal("WAV audio payload is completely silent")
			}
		})
	}
}

func TestAlarmLifecycle(t *testing.T) {
	origPlay := alarmOnceFn
	origStop := alarmStopFn
	t.Cleanup(func() {
		StopAlarm()
		mu.Lock()
		alarmOnceFn = origPlay
		alarmStopFn = origStop
		mu.Unlock()
	})

	var plays atomic.Int32
	var stops atomic.Int32
	played := make(chan struct{}, 4)

	mu.Lock()
	alarmOnceFn = func(stop <-chan struct{}) {
		plays.Add(1)
		select {
		case played <- struct{}{}:
		default:
		}
		<-stop
	}
	alarmStopFn = func() {
		stops.Add(1)
	}
	mu.Unlock()

	if IsAlarmRunning() {
		t.Fatal("alarm should not be running initially")
	}

	StartAlarm()
	StartAlarm() // idempotent while running

	if !IsAlarmRunning() {
		t.Fatal("alarm should report running after StartAlarm")
	}

	select {
	case <-played:
	case <-time.After(time.Second):
		t.Fatal("alarm loop did not invoke play function")
	}

	StopAlarm()
	if IsAlarmRunning() {
		t.Fatal("alarm should not report running after StopAlarm")
	}
	if plays.Load() != 1 {
		t.Fatalf("expected exactly 1 play invocation, got %d", plays.Load())
	}
	if stops.Load() != 1 {
		t.Fatalf("expected 1 platform stop call, got %d", stops.Load())
	}
}

func TestWindowsToastScript(t *testing.T) {
	normal := windowsToastScript(false)
	if !strings.Contains(normal, "TASKALARM_TITLE") || !strings.Contains(normal, "TASKALARM_BODY") {
		t.Fatal("normal toast script must read title and body from env vars")
	}
	if strings.Contains(normal, `scenario="alarm"`) {
		t.Fatal("normal toast script should not set alarm scenario")
	}

	urgent := windowsToastScript(true)
	if !strings.Contains(urgent, `scenario="alarm"`) {
		t.Fatal("urgent toast script must set alarm scenario")
	}
}
