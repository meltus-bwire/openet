package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Optional desktop speech. The hosted simulator only uses assets and browser
// voices. Local tools write audio to stdout, never to a host sound device.
func speechTools() []string {
	if runtime.GOOS == "linux" {
		return []string{"text2wave", "espeak-ng"}
	}
	return nil
}

type speechLine struct {
	Engine string `json:"engine"`
	Gender string `json:"gender"`
	Text   string `json:"text"`
}

func (line speechLine) command() (string, []string, error) {
	if !valid(line.Text, 180) || strings.ContainsAny(line.Text, "\n\r") || (line.Gender != "woman" && line.Gender != "man") {
		return "", nil, errors.New("invalid speech line")
	}
	switch line.Engine {
	case "festival":
		// Fixed expressions select a packaged English voice when installed.
		// The utterance is always plain text on stdin, never Scheme.
		voice := "(if (member 'kal_diphone (voice.list)) (voice_kal_diphone))"
		if line.Gender == "woman" {
			voice = "(if (member 'cmu_us_slt_arctic_hts (voice.list)) (voice_cmu_us_slt_arctic_hts))"
		}
		return "text2wave", []string{"-otype", "riff", "-mode", "fundamental", "-eval", voice}, nil
	case "espeak":
		voice := "en-us+m3"
		if line.Gender == "woman" {
			voice = "en-us+f3"
		}
		return "espeak-ng", []string{"--stdin", "--stdout", "-v", voice}, nil
	default:
		return "", nil, errors.New("unknown speech engine")
	}
}

// Pipes are not seekable. Festival can append its final header, and eSpeak NG
// can leave placeholder sizes. Accept only the mono PCM layout we request.
func speechWAV(b []byte) ([]byte, error) {
	bad := errors.New("invalid speech audio")
	if len(b) < 46 || len(b)%2 != 0 || string(b[:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " ||
		binary.LittleEndian.Uint32(b[16:20]) != 16 || binary.LittleEndian.Uint16(b[20:22]) != 1 ||
		binary.LittleEndian.Uint16(b[22:24]) != 1 || binary.LittleEndian.Uint16(b[34:36]) != 16 ||
		string(b[36:40]) != "data" {
		return nil, bad
	}
	hz := binary.LittleEndian.Uint32(b[24:28])
	if hz < 8000 || hz > 48000 {
		return nil, bad
	}
	end := len(b) - 44
	if end >= 44 && string(b[end:end+4]) == "RIFF" && string(b[end+8:end+16]) == "WAVEfmt " {
		b = b[:end]
	}
	if len(b) <= 44 {
		return nil, bad
	}
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	binary.LittleEndian.PutUint32(b[40:], uint32(len(b)-44))
	return b, nil
}

func synthesize(ctx context.Context, line speechLine) ([]byte, error) {
	program, args, err := line.command()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = "/" // Keep desktop speech tools outside the project directory.
	prepareProcess(cmd)
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(line.Text + "\n")
	out := &capped{max: 2 << 20}
	cmd.Stdout = out
	if err = cmd.Run(); err != nil || out.cut {
		return nil, errors.New("local voice unavailable")
	}
	return speechWAV(out.buf.Bytes())
}

func (s *service) speech(w http.ResponseWriter, r *http.Request) {
	if s.project == nil || s.project.demo || runtime.GOOS != "linux" {
		reply(w, 404, errors.New("local Linux office required"))
		return
	}
	var line speechLine
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(r.Body).Decode(&line) != nil {
		reply(w, 400, errors.New("invalid speech request"))
		return
	}
	if _, _, err := line.command(); err != nil {
		reply(w, 400, err)
		return
	}
	if !s.speechMu.TryLock() {
		reply(w, 429, errors.New("speech busy"))
		return
	}
	defer s.speechMu.Unlock()
	wave, err := synthesize(r.Context(), line)
	if err != nil {
		reply(w, 503, err)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Write(wave)
}
