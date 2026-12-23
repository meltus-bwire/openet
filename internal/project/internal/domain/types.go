package domain

import (
	"context"

	agentapi "github.com/meltus-bwire/openet/internal/agent/api"
	brandapi "github.com/meltus-bwire/openet/internal/brand/api"
	forgeapi "github.com/meltus-bwire/openet/internal/forge/api"
	reviewapi "github.com/meltus-bwire/openet/internal/review/api"
	stackapi "github.com/meltus-bwire/openet/internal/stack/api"
)

type Assignment struct {
	Agent   int    `json:"agent"`
	Title   string `json:"title"`
	Details string `json:"details"`
}

type Task struct {
	AwaitReview    bool               `json:"awaitReview,omitempty"`
	AwaitPublish   bool               `json:"awaitPublish,omitempty"`
	AwaitIssue     bool               `json:"awaitIssue,omitempty"`
	Issue          int                `json:"issue,omitempty"`
	IssueURL       string             `json:"issueUrl,omitempty"`
	IssueNote      string             `json:"issueNote,omitempty"`
	Planned        string             `json:"planned,omitempty"`
	PublishNote    string             `json:"publishNote,omitempty"`
	Revisions      int                `json:"revisions,omitempty"`
	RevisionsSpent bool               `json:"revisionsSpent,omitempty"`
	Answered       []string           `json:"answered,omitempty"`
	Corrected      bool               `json:"corrected,omitempty"`
	Need           string             `json:"need,omitempty"`
	Resumes        int                `json:"resumes,omitempty"`
	Technologies   []string           `json:"technologies,omitempty"`
	Waiting        string             `json:"waiting,omitempty"`
	Report         *reviewapi.Report  `json:"report,omitempty"`
	Requested      bool               `json:"requested,omitempty"`
	StopReview     context.CancelFunc `json:"-"`
	Sandbox        agentapi.Sandbox   `json:"sandbox"`
	Route          string             `json:"route,omitempty"`
	Previous       string             `json:"previous,omitempty"`
	Next           string             `json:"next,omitempty"`
	Feedback       string             `json:"feedback,omitempty"`
	PR             *forgeapi.Pull     `json:"pr,omitempty"`
	Assignment
	ID       string   `json:"id"`
	State    string   `json:"state"`
	Time     int64    `json:"time"`
	Log      []string `json:"log"`
	Branch   string   `json:"branch"`
	Base     string   `json:"base"`
	Folder   string   `json:"folder"`
	Commit   string   `json:"commit"`
	Diff     string   `json:"diff"`
	Result   string   `json:"result"`
	Provider string   `json:"provider"`
	Model    string   `json:"model"`
	Access   string   `json:"access"`
	Stored   bool     `json:"stored,omitempty"`
	Sample   bool     `json:"sample,omitempty"`
}

type Spec struct {
	Title      string `json:"title"`
	Body       string `json:"body"`
	Await      bool   `json:"await,omitempty"`
	Publishing bool   `json:"-"`
	URL        string `json:"url,omitempty"`
	Note       string `json:"note,omitempty"`
}

type Message struct {
	Room     string       `json:"room,omitempty"`
	Scene    string       `json:"scene,omitempty"`
	Model    string       `json:"model,omitempty"`
	Route    string       `json:"route,omitempty"`
	ID       string       `json:"id"`
	Agent    int          `json:"agent,omitempty"`
	To       int          `json:"to,omitempty"`
	Time     int64        `json:"time"`
	Body     string       `json:"body"`
	Task     string       `json:"task,omitempty"`
	Pending  bool         `json:"pending,omitempty"`
	Decision string       `json:"decision,omitempty"`
	Plan     []Assignment `json:"plan,omitempty"`
	Spec     *Spec        `json:"spec,omitempty"`
}

type State struct {
	TalkBudget    int                `json:"talkBudget,omitempty"`
	TalkSpent     int                `json:"talkSpent,omitempty"`
	TalkDay       string             `json:"talkDay,omitempty"`
	LastTalk      int64              `json:"lastTalk,omitempty"`
	Stack         []stackapi.Binding `json:"stack,omitempty"`
	StackRevision string             `json:"stackRevision,omitempty"`
	AutoAssign    bool               `json:"autoAssign,omitempty"`
	AutoResume    bool               `json:"autoResume,omitempty"`
	ContextFiles  []string           `json:"contextFiles,omitempty"`
	Handoffs      []*Handoff         `json:"handoffs,omitempty"`
	Briefs        []*Brief           `json:"briefs,omitempty"`
	Workflow      forgeapi.Workflow  `json:"workflow"`
	BrandRevision string             `json:"brandRevision,omitempty"`
	Brand         *brandapi.Brand    `json:"brand,omitempty"`
	Format        int                `json:"format"`
	Agents        []agentapi.Agent   `json:"agents"`
	Former        map[int]string     `json:"former"`
	Serial        int                `json:"serial"`
	Messages      []*Message         `json:"messages"`
	Events        []*Message         `json:"events"`
	Tasks         []*Task            `json:"tasks"`
	Paused        bool               `json:"paused"`
}

type Conversation struct {
	ID          string `json:"id"`
	Scene       string `json:"scene"`
	Topic       string `json:"topic"`
	Speakers    []int  `json:"speakers"`
	Turns       int    `json:"turns"`
	Next        int    `json:"next"`
	Automatic   bool   `json:"automatic"`
	StartingSBX bool   `json:"startingSBX,omitempty"`
}

type ProjectSummary struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Lead    string `json:"lead"`
	Team    int    `json:"team"`
	Running int    `json:"running"`
	Review  int    `json:"review"`
	Plans   int    `json:"plans"`
}

type Handoff struct {
	Updates []string `json:"updates,omitempty"`
	ID      string   `json:"id"`
	Source  string   `json:"source"`
	Target  string   `json:"target"`
	Agent   int      `json:"agent"`
	Sender  string   `json:"sender"`
	Task    string   `json:"task,omitempty"`
	Body    string   `json:"body"`
	Brief   string   `json:"brief,omitempty"`
	Status  string   `json:"status"`
	Reply   string   `json:"reply,omitempty"`
	Message string   `json:"message,omitempty"`
	Time    int64    `json:"time"`
}

type RouteView struct {
	Handoff
	Work []string `json:"work"`
}

type OfficeSettings struct {
	Revision     string             `json:"revision"`
	Instructions string             `json:"instructions,omitempty"`
	Workflow     *forgeapi.Workflow `json:"workflow,omitempty"`
	CTO          *agentapi.Agent    `json:"cto,omitempty"`
}

type Brief struct {
	ID   string `json:"id"`
	From string `json:"from"`
	Body string `json:"body"`
	Time int64  `json:"time"`
}
