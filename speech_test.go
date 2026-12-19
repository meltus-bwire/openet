package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestSpeechAdapter(t *testing.T) {
	for _, engine := range []string{"festival", "espeak"} {
		for _, gender := range []string{"woman", "man"} {
			line := speechLine{engine, gender, "Working on the dashboard"}
			name, args, err := line.command()
			check(t, err)
			if strings.Contains(strings.Join(args, " "), line.Text) || (name != "text2wave" && name != "espeak-ng") {
				t.Fatal("only literal voice options are allowed in argv")
			}
			if os.Getenv("BITCREW_TEST_SPEECH") == "1" && runtime.GOOS == "linux" {
				audio, err := synthesize(context.Background(), line)
				check(t, err)
				if len(audio) < 1000 || int(binary.LittleEndian.Uint32(audio[40:])) != len(audio)-44 || bytes.Count(audio[44:], []byte{0}) == len(audio)-44 {
					t.Fatalf("invalid audio for %s %s", engine, gender)
				}
			}
		}
	}
	for _, line := range []speechLine{{"other", "man", "Hello"}, {"espeak", "other", "Hello"}, {"festival", "woman", "one\ntwo"}, {"festival", "man", strings.Repeat("a", 181)}, {"espeak", "woman", ""}} {
		if _, _, err := line.command(); err == nil {
			t.Fatal("accepted invalid speech request")
		}
	}
}

func TestSpeechHeaders(t *testing.T) {
	header := make([]byte, 44)
	copy(header, "RIFF")
	copy(header[8:], "WAVEfmt ")
	header[16], header[20], header[22], header[34] = 16, 1, 1, 16
	binary.LittleEndian.PutUint32(header[24:], 22050)
	copy(header[36:], "data")
	if _, err := speechWAV(header); err == nil {
		t.Fatal("accepted empty audio")
	}
	if _, err := speechWAV(make([]byte, 240)); err == nil {
		t.Fatal("accepted invalid header")
	}
	for _, trailer := range [][]byte{nil, header} {
		raw := append(append(bytes.Clone(header), make([]byte, 100)...), trailer...)
		wave, err := speechWAV(raw)
		check(t, err)
		if len(wave) != 144 || binary.LittleEndian.Uint32(wave[4:]) != 136 || binary.LittleEndian.Uint32(wave[40:]) != 100 {
			t.Fatal("unexpected sizes on repaired pipe header")
		}
	}
}

func TestSpeechAccess(t *testing.T) {
	p := newProject(1)
	s := &service{host: "127.0.0.1:7440", token: nonce(), project: p}
	for _, tc := range []struct {
		token, origin string
		expected      int
	}{{"", "", 403}, {s.token, "https://unrelated.invalid", 403}, {s.token, "", 400}} {
		req := httptest.NewRequest("POST", "http://"+s.host+"/api/speech", strings.NewReader("{}"))
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("X-Bitcrew", tc.token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, req)
		if w.Code != tc.expected && !(runtime.GOOS != "linux" && tc.expected == 400 && w.Code == 404) {
			t.Fatalf("unexpected status %d", w.Code)
		}
	}
	hosted := &service{sessions: map[string]*Project{}}
	req := httptest.NewRequest("POST", "http://example.org/api/speech", strings.NewReader(`{"engine":"festival","gender":"man","text":"hello"}`))
	req.Header.Set("X-Bitcrew", nonce())
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	hosted.handler().ServeHTTP(w, req)
	if w.Code != 404 {
		t.Fatal("simulator must not invoke host speech tools")
	}
}
