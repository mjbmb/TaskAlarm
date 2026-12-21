package sound

import (
	"bytes"
	"encoding/binary"
	"math"
	"sync"
)

const (
	wavSampleRate    = 22050
	wavBitsPerSample = 16
	wavChannels      = 1
)

type toneSegment struct {
	freqHz     float64 // 0 produces silence
	durationMs int
	amplitude  float64 // 0.0..1.0
}

var (
	reminderWAVOnce sync.Once
	reminderWAVData []byte

	alarmWAVOnce sync.Once
	alarmWAVData []byte
)

// reminderWAV returns a gentle two-note chime encoded as PCM WAV.
func reminderWAV() []byte {
	reminderWAVOnce.Do(func() {
		reminderWAVData = buildWAV([]toneSegment{
			{freqHz: 523.25, durationMs: 160, amplitude: 0.35}, // C5
			{freqHz: 0, durationMs: 40, amplitude: 0},
			{freqHz: 659.25, durationMs: 240, amplitude: 0.35}, // E5
		})
	})
	return reminderWAVData
}

// alarmWAV returns a distinct three-pulse alarm tone encoded as PCM WAV.
func alarmWAV() []byte {
	alarmWAVOnce.Do(func() {
		alarmWAVData = buildWAV([]toneSegment{
			{freqHz: 880.0, durationMs: 180, amplitude: 0.55}, // A5
			{freqHz: 0, durationMs: 100, amplitude: 0},
			{freqHz: 880.0, durationMs: 180, amplitude: 0.55},
			{freqHz: 0, durationMs: 100, amplitude: 0},
			{freqHz: 1046.5, durationMs: 260, amplitude: 0.55}, // C6
			{freqHz: 0, durationMs: 280, amplitude: 0},
		})
	})
	return alarmWAVData
}

// buildWAV synthesizes a 16-bit mono PCM RIFF/WAVE file from tone segments.
func buildWAV(segments []toneSegment) []byte {
	totalSamples := 0
	for _, s := range segments {
		totalSamples += wavSampleRate * s.durationMs / 1000
	}

	dataSize := uint32(totalSamples * wavChannels * (wavBitsPerSample / 8))
	byteRate := uint32(wavSampleRate * wavChannels * (wavBitsPerSample / 8))
	blockAlign := uint16(wavChannels * (wavBitsPerSample / 8))

	buf := bytes.NewBuffer(make([]byte, 0, 44+int(dataSize)))
	buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(36)+dataSize)
	buf.WriteString("WAVE")

	buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16))               // PCM fmt chunk size
	_ = binary.Write(buf, binary.LittleEndian, uint16(1))                // AudioFormat = PCM
	_ = binary.Write(buf, binary.LittleEndian, uint16(wavChannels))      // NumChannels
	_ = binary.Write(buf, binary.LittleEndian, uint32(wavSampleRate))    // SampleRate
	_ = binary.Write(buf, binary.LittleEndian, byteRate)                 // ByteRate
	_ = binary.Write(buf, binary.LittleEndian, blockAlign)               // BlockAlign
	_ = binary.Write(buf, binary.LittleEndian, uint16(wavBitsPerSample)) // BitsPerSample

	buf.WriteString("data")
	_ = binary.Write(buf, binary.LittleEndian, dataSize)

	fadeSamples := wavSampleRate * 12 / 1000 // 12 ms smooth fade-in/out to prevent clicks
	for _, seg := range segments {
		n := wavSampleRate * seg.durationMs / 1000
		for i := 0; i < n; i++ {
			var sample int16
			if seg.freqHz > 0 && seg.amplitude > 0 {
				env := 1.0
				if fadeSamples > 0 {
					if i < fadeSamples {
						env = float64(i) / float64(fadeSamples)
					} else if i >= n-fadeSamples {
						env = float64(n-1-i) / float64(fadeSamples)
					}
				}
				t := float64(i) / float64(wavSampleRate)
				val := math.Sin(2*math.Pi*seg.freqHz*t) * seg.amplitude * env
				sample = int16(val * math.MaxInt16)
			}
			_ = binary.Write(buf, binary.LittleEndian, sample)
		}
	}

	return buf.Bytes()
}
