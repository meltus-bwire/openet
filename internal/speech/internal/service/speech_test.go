package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/meltus-bwire/openet/internal/testkit"
)

func TestSpeechAdapter(test *testing.T) {
	for _, engine := range []string{"festival", "espeak"} {
		for _, gender := range []string{"woman", "man"} {
			line := Line{engine, gender, "Working on the dashboard"}
			name, args, err := line.Command()
			testkit.Check(test, err)
			if strings.Contains(strings.Join(args, " "), line.Text) || (name != "text2wave" && name != "espeak-ng") {
				test.Fatal("only literal voice options are allowed in argv")
			}
			if os.Getenv("OPENET_TEST_SPEECH") == "1" && runtime.GOOS == "linux" {
				audio, err := Synthesize(context.Background(), line)
				testkit.Check(test, err)
				if len(audio) < 1000 || int(binary.LittleEndian.Uint32(audio[40:])) != len(audio)-44 || bytes.Count(audio[44:], []byte{0}) == len(audio)-44 {
					test.Fatalf("invalid audio for %s %s", engine, gender)
				}
			}
		}
	}
	for _, line := range []Line{{"other", "man", "Hello"}, {"espeak", "other", "Hello"}, {"festival", "woman", "one\ntwo"}, {"festival", "man", strings.Repeat("a", 181)}, {"espeak", "woman", ""}} {
		if _, _, err := line.Command(); err == nil {
			test.Fatal("accepted invalid speech request")
		}
	}
}

func TestSpeechHeaders(test *testing.T) {
	header := make([]byte, 44)
	copy(header, "RIFF")
	copy(header[8:], "WAVEfmt ")
	header[16], header[20], header[22], header[34] = 16, 1, 1, 16
	binary.LittleEndian.PutUint32(header[24:], 22050)
	copy(header[36:], "data")
	if _, err := speechWAV(header); err == nil {
		test.Fatal("accepted empty audio")
	}
	if _, err := speechWAV(make([]byte, 240)); err == nil {
		test.Fatal("accepted invalid header")
	}
	for _, trailer := range [][]byte{nil, header} {
		raw := append(append(bytes.Clone(header), make([]byte, 100)...), trailer...)
		wave, err := speechWAV(raw)
		testkit.Check(test, err)
		if len(wave) != 144 || binary.LittleEndian.Uint32(wave[4:]) != 136 || binary.LittleEndian.Uint32(wave[40:]) != 100 {
			test.Fatal("unexpected sizes on repaired pipe header")
		}
	}
}
