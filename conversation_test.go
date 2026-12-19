package main

import (
	"strings"
	"testing"
)

func TestSpeakerContext(t *testing.T) {
	p := simulator(true)
	c := &Conversation{ID: "chat", Topic: "How should we handle expired links?", Scene: "talk", Speakers: []int{1, 2}, Turns: 2}
	lead := p.localTurn(p.Agents[0], c)
	if !strings.Contains(lead, "Kai") || !strings.Contains(lead, c.Topic) || strings.Contains(lead, "session endpoints") {
		t.Fatal(lead)
	}
	p.say(3, "Different conversation").Room = "unrelated"
	p.say(1, "What should the user see?").Room = c.ID
	c.Next++
	answer := p.localTurn(p.Agents[1], c)
	if !strings.Contains(answer, "What should the user see?") || !strings.Contains(answer, "Build sign-in page") || !strings.Contains(answer, "on screen") || strings.Contains(answer, "Different conversation") {
		t.Fatal(answer)
	}
	prompt := p.talkPrompt(p.Agents[1], c)
	if strings.Contains(prompt, "Different conversation") || !strings.Contains(prompt, "What should the user see?") {
		t.Fatal(prompt)
	}
	c.Scene = "stand"
	stand := p.localTurn(p.Agents[1], c)
	if !strings.Contains(stand, "(running)") || !strings.Contains(stand, c.Topic) {
		t.Fatal(stand)
	}
	c.Scene = "coffee"
	c.Topic = ""
	if strings.Contains(p.localTurn(p.Agents[1], c), "Build sign-in page") {
		t.Error("idle break forced project context")
	}
}
