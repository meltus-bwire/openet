package service

import (
	"context"
	"encoding/binary"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/meltus-bwire/openet/internal/shared"
)

const (
	speechPlatform        = "linux"
	maximumLineCharacters = 180
	womanVoice            = "woman"
	manVoice              = "man"
)

type engine struct {
	id        string
	program   string
	arguments func(voice string) []string
}

var festivalVoices = map[string]string{
	womanVoice: "(if (member 'cmu_us_slt_arctic_hts (voice.list)) (voice_cmu_us_slt_arctic_hts))",
	manVoice:   "(if (member 'kal_diphone (voice.list)) (voice_kal_diphone))",
}

var espeakVoices = map[string]string{
	womanVoice: "en-us+f3",
	manVoice:   "en-us+m3",
}

var engines = []engine{
	{
		id:      "festival",
		program: "text2wave",
		arguments: func(voice string) []string {
			return []string{"-otype", "riff", "-mode", "fundamental", "-eval", festivalVoices[voice]}
		},
	},
	{
		id:      "espeak",
		program: "espeak-ng",
		arguments: func(voice string) []string {
			return []string{"--stdin", "--stdout", "-v", espeakVoices[voice]}
		},
	},
}

// Tools lists the speech executables supported on this platform.
// @returns the executable names on Linux, and nil elsewhere.
func Tools() []string {
	if runtime.GOOS != speechPlatform {
		return nil
	}
	var programs []string
	for _, candidate := range engines {
		programs = append(programs, candidate.program)
	}
	return programs
}

type Line struct {
	Engine string `json:"engine"`
	Gender string `json:"gender"`
	Text   string `json:"text"`
}

// Command validates the line and selects the speech program and its arguments.
// @returns the program name, its fixed arguments, and an error when the text, gender or
// engine is invalid.
func (line Line) Command() (string, []string, error) {
	if !shared.Valid(line.Text, maximumLineCharacters) || strings.ContainsAny(line.Text, "\n\r") || (line.Gender != womanVoice && line.Gender != manVoice) {
		return "", nil, errors.New("invalid speech line")
	}
	for _, candidate := range engines {
		if candidate.id == line.Engine {
			return candidate.program, candidate.arguments(line.Gender), nil
		}
	}
	return "", nil, errors.New("unknown speech engine")
}

const (
	headerBytes         = 44
	minimumAudioBytes   = headerBytes + bytesPerSample
	bytesPerSample      = 2
	riffSizeOffset      = 4
	formatOffset        = 8
	formatChunkOffset   = 16
	audioFormatOffset   = 20
	channelCountOffset  = 22
	sampleRateOffset    = 24
	sampleRateEnd       = 28
	bitsPerSampleOffset = 34
	dataMarkerOffset    = 36
	dataSizeOffset      = 40
	bytesBeforeRiffSize = 8
	formatChunkBytes    = 16
	pulseCodeModulation = 1
	monoChannels        = 1
	bitsPerSample       = 16
	minimumSampleRate   = 8000
	maximumSampleRate   = 48000
	riffMarker          = "RIFF"
	waveFormatMarker    = "WAVEfmt "
	dataMarker          = "data"
)

var errInvalidAudio = errors.New("invalid speech audio")

func hasWaveHeader(data []byte) bool {
	return string(data[:riffSizeOffset]) == riffMarker && string(data[formatOffset:formatChunkOffset]) == waveFormatMarker
}

func speechWAV(data []byte) ([]byte, error) {
	order := binary.LittleEndian
	if len(data) < minimumAudioBytes || len(data)%bytesPerSample != 0 || !hasWaveHeader(data) ||
		order.Uint32(data[formatChunkOffset:audioFormatOffset]) != formatChunkBytes ||
		order.Uint16(data[audioFormatOffset:channelCountOffset]) != pulseCodeModulation ||
		order.Uint16(data[channelCountOffset:sampleRateOffset]) != monoChannels ||
		order.Uint16(data[bitsPerSampleOffset:dataMarkerOffset]) != bitsPerSample ||
		string(data[dataMarkerOffset:dataSizeOffset]) != dataMarker {
		return nil, errInvalidAudio
	}
	rate := order.Uint32(data[sampleRateOffset:sampleRateEnd])
	if rate < minimumSampleRate || rate > maximumSampleRate {
		return nil, errInvalidAudio
	}
	trailer := len(data) - headerBytes
	if trailer >= headerBytes && hasWaveHeader(data[trailer:]) {
		data = data[:trailer]
	}
	if len(data) <= headerBytes {
		return nil, errInvalidAudio
	}
	order.PutUint32(data[riffSizeOffset:], uint32(len(data)-bytesBeforeRiffSize))
	order.PutUint32(data[dataSizeOffset:], uint32(len(data)-headerBytes))
	return data, nil
}

// Synthesize runs the speech program for a line and repairs the audio header.
// @param ctx bounds the run
// @param line the sentence, voice and engine
// @returns mono 16-bit WAV audio, and an error when the line is invalid or synthesis
// fails.
func Synthesize(ctx context.Context, line Line) ([]byte, error) {
	program, args, err := line.Command()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, synthesizeTimeoutSeconds*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = "/"
	shared.PrepareProcess(cmd)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(line.Text + "\n")
	out := &shared.Capped{Max: maximumAudioMebibytes << mebibyteShift}
	cmd.Stdout = out
	if err = cmd.Run(); err != nil || out.Cut {
		return nil, errors.New("local voice unavailable")
	}
	return speechWAV(out.Buf.Bytes())
}
