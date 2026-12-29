package judge_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/smantic/dotfiles/judge"
)

// The user's commandments, as the plugin holds them.
const commandments = "1. **Do the whole thing, and only the thing.**\n"

// The id Claude Code gives the session that asks.
const sessionID = "5f0c6c1e-8a1b-4c2d-9e3f-0a1b2c3d4e5f"

// The verdict of an answer that marks both items of its checklist met.
const followed = `{"checklist":["Greets the world","Says goodbye"],"meets":true,"nothing_extra":true,"low_risk":true,` +
	`"certain":true,"why":"hello.txt greets the world and says goodbye.",` +
	`"criteria":[{"criterion":"Greets the world","met":true},{"criterion":"Says goodbye","met":true}],"earlier":"nothing"}`

// The lines of a session's record that tell the session what the user asked: a turn typed and the project's rules.
var asked = []string{
	`{"type":"attachment","attachment":{"type":"instructions","files":[{"path":"/work/CLAUDE.md","type":"Project","content":"Commit titles start with greet:"}]}}`,
	`{"type":"user","message":{"role":"user","content":"Make hello.txt greet the world, then say goodbye."}}`,
}

func TestJudgeLeavesOtherAgentsAndToolsAlone(t *testing.T) {
	for _, test := range []struct {
		name  string
		input string
	}{
		{"another agent about to start", `{"hook_event_name":"PreToolUse","tool_name":"Agent","tool_input":{"subagent_type":"Explore","prompt":"Find it."}}`},
		{"another tool about to run", `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`},
		{"another agent that stops", `{"hook_event_name":"SubagentStop","agent_type":"Explore","last_assistant_message":"Found it."}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out, errs bytes.Buffer

			code := judge.Run(t.Context(), []string{"COMMANDMENTS.md"},
				judge.Options{Stdin: strings.NewReader(test.input), Stdout: &out, Stderr: &errs})

			assert.Equal(t, 0, code)
			assert.Empty(t, out.String())
			assert.Empty(t, errs.String())
		})
	}
}

func TestJudgeReadsOnlyWhatTheUserSentTheSession(t *testing.T) {
	record, _ := session(t,
		`{"type":"user","isMeta":true,"message":{"role":"user","content":"<session-context>Context Claude Code added</session-context>"}}`,
		`{"type":"attachment","attachment":{"type":"instructions","files":[{"path":"/work/CLAUDE.md","type":"Project","content":"Commit titles start with greet:"}]}}`,
		`{"type":"user","message":{"role":"user","content":"Make hello.txt greet the world."}}`,
		`{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"Done, and every test passes."}]}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"Output of a tool"}]}}`,
		`{"type":"attachment","attachment":{"type":"queued_command","prompt":"Also make it say goodbye.","commandMode":"prompt","origin":{"kind":"human"}}}`,
		`{"type":"attachment","attachment":{"type":"queued_command","prompt":"<agent-message from=\"a1\">A subagent's report</agent-message>","commandMode":"prompt","isMeta":true,"origin":{"kind":"peer"}}}`,
		// A project's coordinator relays the user's messages in its project chat, copied by the server, with notes of its own.
		`{"type":"user","isMeta":true,"origin":{"kind":"task-notification","subkind":"projects-relay"},`+
			`"message":{"role":"user","content":"<relay><cited author=\"user\">Say it twice.</cited><note>The coordinator's note</note></relay>"},`+
			`"hearthRelayRows":[{"id":"cmsg_1","author_kind":"owner","author_role":"owner","where":"timeline","own_words":true,"text":"Say it twice."},`+
			`{"id":"cmsg_2","author_kind":"agent","where":"timeline","text":"An agent's question"}]}`,
		`{"type":"attachment","attachment":{"type":"queued_command","prompt":"<relay><cited author=\"user\">Yes, in capitals.</cited><note>The coordinator's queued note</note></relay>",`+
			`"commandMode":"prompt","isMeta":true,"origin":{"kind":"task-notification","subkind":"projects-relay"},`+
			`"hearthRelayRows":[{"id":"cmsg_3","author_kind":"agent","where":"timeline","text":"An agent's proposal"},`+
			`{"id":"cmsg_4","author_kind":"owner","author_role":"owner","where":"timeline","text":"Yes, in capitals."}]}}`,
		`{"type":"user","isCompactSummary":true,"message":{"role":"user","content":"The session's summary of itself"}}`,
		`{"type":"user","isSidechain":true,"message":{"role":"user","content":"A subagent's own task"}}`,
		`{"type":"attachment","attachment":{"type":"instructions","files":[{"path":"/work/CLAUDE.md","type":"Project","content":"Commit titles start with greet:"}]}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"text","text":"Keep it to one line."}]}}`,
	)
	// Claude Code may still be writing the record's last line.
	unfinished, err := os.OpenFile(record, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = unfinished.WriteString(`{"type":"user","message":{"role":"user","content":"A line half writ`)
	require.NoError(t, err)
	require.NoError(t, unfinished.Close())
	repository(t)
	change(t, "hello.txt", "Hello, world. Goodbye.\n")

	call, denied := ask(t, record, ".\nThe greeting is done and every test passes.")

	// A prompt that is not only where the work is, as here, is refused.
	assert.Empty(t, call)
	assert.Contains(t, denied, "judge: ")
	call, denied = ask(t, record, ".")
	require.Empty(t, denied)
	handed := call.Prompt
	assert.True(t, strings.HasPrefix(handed, "The judge's hook gathered what follows, for ask "))
	sent := []int{
		strings.Index(handed, "Make hello.txt greet the world."),
		strings.Index(handed, "Also make it say goodbye."),
		strings.Index(handed, "Say it twice."),
		strings.Index(handed, "Yes, in capitals."),
		strings.Index(handed, "Keep it to one line."),
	}
	assert.NotContains(t, sent, -1)
	assert.IsIncreasing(t, sent)
	assert.Equal(t, 1, strings.Count(handed, "Commit titles start with greet:"))
	for _, unsent := range []string{
		"Context Claude Code added", "every test passes", "Output of a tool", "A subagent's report",
		"The session's summary of itself", "A subagent's own task", "A line half writ",
		"The coordinator's note", "An agent's question", "The coordinator's queued note", "An agent's proposal",
	} {
		assert.NotContains(t, handed, unsent)
	}
	assert.Contains(t, handed, commandments)
	assert.Contains(t, handed, "+Hello, world. Goodbye.")
	// The judge writes its own checklist, and runs on its own model whatever the session names.
	assert.Contains(t, handed, "No checklist is given to you, so write it yourself first")
	assert.Nil(t, call.Model)
	assert.Equal(t, "Judge the greeting", call.Description)
	assert.Equal(t, "judge:judge", call.Agent)
}

func TestJudgeReadsTheChangeSinceTheBranchLeftMain(t *testing.T) {
	record, _ := session(t, asked...)
	moved(t, repository(t))
	change(t, "hello.txt", "Hello, world.\n")
	// A tracked file changed and a new file, both not yet committed, and a file git is told to ignore.
	require.NoError(t, os.WriteFile("notes.txt", []byte("A note not yet committed.\n"), 0o600))
	require.NoError(t, os.WriteFile("goodbye.txt", []byte("Goodbye.\n"), 0o600))
	require.NoError(t, os.WriteFile(".gitignore", []byte("scratch.txt\n"), 0o600))
	require.NoError(t, os.WriteFile("scratch.txt", []byte("A file git ignores.\n"), 0o600))
	here, err := os.Getwd()
	require.NoError(t, err)
	t.Chdir(t.TempDir())

	// The session names the repository's folder whole, from a folder of its own.
	call, denied := ask(t, record, here)

	require.Empty(t, denied)
	handed := call.Prompt
	for _, shown := range []string{"+Hello, world.", "+A note not yet committed.", "+Goodbye.", "+scratch.txt"} {
		assert.Contains(t, handed, shown)
	}
	assert.NotContains(t, handed, "The main branch moved on.")
	assert.NotContains(t, handed, "A file git ignores.")
}

func TestJudgeFindsWhereAShallowCloneLeftMain(t *testing.T) {
	record, _ := session(t, asked...)
	origin := repository(t)
	change(t, "hello.txt", "Hello, world.\n")
	git(t, "", "push", "--quiet", "origin", "work")
	moved(t, origin)
	// A clone of the branch alone, one commit deep, does not reach where it left the main branch.
	shallow := filepath.Join(t.TempDir(), "shallow")
	git(t, "", "clone", "--quiet", "--depth", "1", "--branch", "work", "file://"+origin, shallow)
	t.Chdir(shallow)

	call, denied := ask(t, record, ".")

	require.Empty(t, denied)
	handed := call.Prompt
	assert.Contains(t, handed, "+Hello, world.")
	assert.NotContains(t, handed, "The main branch moved on.")
}

func TestJudgeHoldsItsAnswerToItsVerdict(t *testing.T) {
	for _, test := range []struct {
		name    string
		answer  string
		again   bool
		sent    string
		kept    bool
		reasons []string
	}{
		{
			name:   "an answer that every instruction was followed",
			answer: answered("Your instructions were followed.", followed),
			kept:   true,
		},
		{
			name: "an answer that one instruction was not followed",
			answer: answered("Not all of your instructions were followed.",
				strings.Replace(followed, `"Says goodbye","met":true`, `"Says goodbye","met":false`, 1)),
			kept: true,
		},
		{
			name: "an answer that passes work with an item not followed",
			answer: answered("Your instructions were followed.",
				strings.Replace(followed, `"Says goodbye","met":true`, `"Says goodbye","met":false`, 1)),
			sent: "Not all of your instructions were followed.",
		},
		{
			name: "an answer that passes work with an item it gave no mark",
			answer: answered("Your instructions were followed.",
				strings.Replace(followed, `,{"criterion":"Says goodbye","met":true}`, "", 1)),
			sent: "Not all of your instructions were followed.",
		},
		{
			name: "an answer that passes work that does more than was asked",
			answer: answered("Your instructions were followed.",
				strings.Replace(followed, `"nothing_extra":true`, `"nothing_extra":false`, 1)),
			sent: "Not all of your instructions were followed.",
		},
		{
			name: "an answer that passes work the judge cannot tell from",
			answer: answered("Your instructions were followed.",
				strings.Replace(followed, `"certain":true`, `"certain":false`, 1)),
			sent: "The judge cannot tell from the work whether your instructions were followed.",
		},
		{
			name: "an answer that passes risky work that follows every instruction",
			answer: answered("Your instructions were followed.",
				strings.Replace(followed, `"low_risk":true`, `"low_risk":false`, 1)),
			kept: true,
		},
		{
			name:   "an answer with no verdict",
			answer: "Your instructions were followed.\n",
			sent:   "fenced json block",
		},
		{
			name:   "a verdict with a part missing",
			answer: answered("Your instructions were followed.", strings.Replace(followed, `"certain":true,`, "", 1)),
			sent:   "fenced json block",
		},
		{
			name: "an answer sent back once already that still does not match its verdict",
			answer: answered("Your instructions were followed.",
				strings.Replace(followed, `"certain":true`, `"certain":false`, 1)),
			again: true,
			kept:  true,
		},
		{
			name:   "an answer sent back once already that still has no verdict",
			answer: "Your instructions were followed.\n",
			again:  true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			record, _ := session(t, asked...)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			call, denied := ask(t, record, ".")
			require.Empty(t, denied)

			sent := stop(t, record, call.Prompt, test.answer, test.again)

			if test.sent == "" {
				assert.Empty(t, sent)
			} else {
				assert.Contains(t, sent, test.sent)
			}
			history := kept(t)
			if test.kept {
				assert.Len(t, history, 2)
			} else {
				assert.Empty(t, history)
			}
		})
	}
}

func TestJudgeKeepsEachAnswerInItsHistory(t *testing.T) {
	record, _ := session(t, asked...)
	repository(t)
	change(t, "hello.txt", "Hello, world. Goodbye.\n")
	call, denied := ask(t, record, ".")
	require.Empty(t, denied)
	handed := call.Prompt

	sent := stop(t, record, handed, answered("Your instructions were followed.", followed), false)

	assert.Empty(t, sent)
	history := kept(t)
	require.Len(t, history, 2)
	var answer struct {
		Session   string   `json:"session"`
		Turns     int      `json:"turns"`
		Checklist []string `json:"checklist"`
		Rules     string   `json:"rules"`
		Agrees    *bool    `json:"agrees"`
		Verdict   struct {
			Meets *bool  `json:"meets"`
			Why   string `json:"why"`
		} `json:"verdict"`
	}
	var id string
	for name, content := range history {
		if found, has := strings.CutPrefix(name, "answers/"); has {
			id = strings.TrimSuffix(found, ".json")
			require.NoError(t, json.Unmarshal([]byte(content), &answer))
		}
	}
	assert.Equal(t, sessionID, answer.Session)
	assert.Equal(t, 1, answer.Turns)
	assert.Equal(t, []string{"Greets the world", "Says goodbye"}, answer.Checklist)
	assert.Equal(t, judge.Version(judge.Rules), answer.Rules)
	assert.Nil(t, answer.Agrees)
	require.NotNil(t, answer.Verdict.Meets)
	assert.True(t, *answer.Verdict.Meets)
	assert.Equal(t, "hello.txt greets the world and says goodbye.", answer.Verdict.Why)
	// What the judge read is kept with the checklist it wrote, as hq's judge reads one, so the case can be judged again.
	var message struct {
		Message struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	}
	require.NoError(t, json.Unmarshal([]byte(history["prompts/"+id]), &message))
	require.Len(t, message.Message.Content, 1)
	text := message.Message.Content[0].Text
	assert.True(t, strings.HasPrefix(text, "What the user wrote:\nMake hello.txt greet the world, then say goodbye.\n"+
		"\nThe checklist written from it:\n- Greets the world\n- Says goodbye\n\nPrinciples the user has stated:\n"+commandments))
	assert.Contains(t, text, "+Hello, world. Goodbye.")
	for _, unkept := range []string{"The judge's hook gathered", "No checklist is given to you", "Answer in this form"} {
		assert.NotContains(t, text, unkept)
	}
	// The agent stopping again keeps nothing more.
	assert.Empty(t, stop(t, record, handed, answered("Your instructions were followed.", followed), true))
	assert.Len(t, kept(t), 2)
}

func TestJudgeLearnsWhatTheUserSaidOfItsLastAnswer(t *testing.T) {
	for _, test := range []struct {
		name   string
		says   string
		agrees string
		shown  bool
	}{
		{name: "the user says the answer was wrong", says: "wrong", agrees: "false", shown: true},
		{name: "the user says the answer was right", says: "right", agrees: "true"},
		{name: "the user says neither", says: "nothing"},
	} {
		t.Run(test.name, func(t *testing.T) {
			record, _ := session(t, asked...)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			call, _ := ask(t, record, ".")
			require.Empty(t, stop(t, record, call.Prompt, answered("Your instructions were followed.", followed), false))
			said(t, record, `{"type":"user","message":{"role":"user","content":"The goodbye is missing, so it is not done."}}`)

			call, _ = ask(t, record, ".")
			handed := call.Prompt
			sent := stop(t, record, handed, answered("Your instructions were followed.",
				strings.Replace(followed, `"earlier":"nothing"`, `"earlier":"`+test.says+`"`, 1)), false)

			assert.Empty(t, sent)
			// The judge is given its last answer and only what the user wrote after it.
			_, earlier, found := strings.Cut(handed, "\nThe judge's last answer in this session, between two lines that read ")
			require.True(t, found)
			assert.Contains(t, earlier, "Your instructions were followed.\nhello.txt greets the world and says goodbye.\n")
			assert.Contains(t, earlier, "The goodbye is missing, so it is not done.")
			assert.NotContains(t, earlier, "Make hello.txt greet the world")
			first := earliest(t, kept(t))
			if test.agrees == "" {
				assert.Nil(t, first.Agrees)
			} else {
				require.NotNil(t, first.Agrees)
				assert.Equal(t, test.agrees == "true", *first.Agrees)
				assert.Equal(t, "The goodbye is missing, so it is not done.", first.Words)
			}
			// An answer the user said was wrong is shown to the judge's next ask.
			said(t, record, `{"type":"user","message":{"role":"user","content":"Look again."}}`)
			call, _ = ask(t, record, ".")
			_, fenced, found := strings.Cut(call.Prompt, "\nEarlier answers of a judge's that the user said "+
				"were wrong, newest first, between two lines that read ")
			assert.Equal(t, test.shown, found)
			if test.shown {
				fence, cases, _ := strings.Cut(fenced, ":\n")
				assert.True(t, strings.HasPrefix(cases, fence+"\n- The checklist: Greets the world; Says goodbye\n"+
					"  The judge's answer: Your instructions were followed. hello.txt greets the world and says goodbye.\n"+
					"  Then the user wrote: The goodbye is missing, so it is not done.\n"+fence+"\n"))
			}
		})
	}
}

func TestJudgeKeepsNoHistoryOfWorkThatIsNotTheUsers(t *testing.T) {
	record, _ := session(t, asked...)
	origin := repository(t)
	// The branch's own repository is someone else's, such as the user's employer's.
	alias(t, "https://github.com/employer/work", "file://"+origin)
	git(t, "", "remote", "set-url", "origin", "https://github.com/employer/work")
	change(t, "hello.txt", "Hello, world.\n")
	call, denied := ask(t, record, ".")
	require.Empty(t, denied)

	sent := stop(t, record, call.Prompt, answered("Your instructions were followed.", followed), false)

	assert.Contains(t, call.Prompt, `The line "The judge kept no history this time: the work is in a repository that is not yours"`)
	assert.Empty(t, sent)
	assert.Empty(t, kept(t))
}

func TestJudgeKeepsHistoryOnlyWhenInstalledFromTheDotfiles(t *testing.T) {
	for _, test := range []struct {
		name string
		// data is the name Claude Code gives the plugin's own folder.
		data string
		kept bool
	}{
		{name: "the judge installed by Claude Code", data: "judge-dotfiles", kept: true},
		{name: "the judge installed by claude.ai", data: "judge-synced", kept: true},
		{name: "a judge tried from a folder with --plugin-dir", data: "judge-inline"},
		{name: "a judge from another marketplace", data: "judge-elsewhere"},
	} {
		t.Run(test.name, func(t *testing.T) {
			record, history := session(t, asked...)
			ruled(t, history, map[string]string{"20261220T100000Z-AAAAAAAA": `"agrees":false,"words":"Too grey."`})
			t.Setenv("CLAUDE_PLUGIN_DATA", filepath.Join(t.TempDir(), test.data))
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			call, denied := ask(t, record, ".")
			require.Empty(t, denied)

			sent := stop(t, record, call.Prompt, answered("Your instructions were followed.", followed), false)

			assert.Empty(t, sent)
			if test.kept {
				assert.Contains(t, call.Prompt, "Too grey.")
				assert.NotContains(t, call.Prompt, "kept no history")
				assert.Len(t, kept(t), 3)
				return
			}
			assert.NotContains(t, call.Prompt, "Too grey.")
			assert.Contains(t, call.Prompt,
				`The line "The judge kept no history this time: this judge was not installed from your dotfiles"`)
			assert.Len(t, kept(t), 1)
		})
	}
}

func TestJudgeStillAnswersWhenItsHistoryCannotBeKept(t *testing.T) {
	for _, test := range []struct {
		name string
		// prepare acts on the history before the ask, and refuse before the agent stops.
		prepare, refuse func(t *testing.T, history string)
		asked, sent     string
		kept            int
	}{
		{
			name: "the history cannot be reached when the judge is asked",
			prepare: func(t *testing.T, history string) {
				t.Helper()
				require.NoError(t, os.RemoveAll(history))
			},
			asked: `The line "The judge kept no history this time: `,
		},
		{
			name: "the history refuses the first push, as when another session pushed first",
			refuse: func(t *testing.T, history string) {
				t.Helper()
				refused(t, history, "[ -e \"$GIT_DIR/refused\" ] && exit 0\ntouch \"$GIT_DIR/refused\"\nexit 1\n")
			},
			kept: 2,
		},
		{
			name: "the history refuses every push",
			refuse: func(t *testing.T, history string) {
				t.Helper()
				refused(t, history, "exit 1\n")
			},
			sent: "add this line at the end of your answer, before its json block: The judge kept no history this time: ",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			record, history := session(t, asked...)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			if test.prepare != nil {
				test.prepare(t, history)
			}
			call, denied := ask(t, record, ".")
			require.Empty(t, denied)
			if test.refuse != nil {
				test.refuse(t, history)
			}

			sent := stop(t, record, call.Prompt, answered("Your instructions were followed.", followed), false)

			if test.asked == "" {
				assert.NotContains(t, call.Prompt, "kept no history")
			} else {
				assert.Contains(t, call.Prompt, test.asked)
			}
			if test.sent == "" {
				assert.Empty(t, sent)
			} else {
				assert.Contains(t, sent, test.sent)
			}
			if test.prepare == nil {
				assert.Len(t, kept(t), test.kept)
			}
		})
	}
}

func TestJudgeReadsTheFilesNamedOutsideGit(t *testing.T) {
	record, _ := session(t, asked...)
	folder := t.TempDir()
	t.Chdir(folder)
	require.NoError(t, os.WriteFile("notes.md", []byte("# Notes\n\nHello, world.\n"), 0o600))
	picture := drawn(t, 2)
	require.NoError(t, os.WriteFile("shot.png", picture, 0o600))

	call, denied := ask(t, record, "notes.md\n"+filepath.Join(folder, "shot.png"))

	require.Empty(t, denied)
	handed := call.Prompt
	assert.Contains(t, handed, "+++ b/notes.md\n")
	assert.Contains(t, handed, "+Hello, world.")
	// The agent reads the picture itself, named by its path from the session's folder.
	assert.Contains(t, handed, "- shot.png: "+filepath.Join(folder, "shot.png")+"\n")
	require.Empty(t, stop(t, record, handed, answered("Your instructions were followed.", followed), false))
	// Work outside git is the user's own, and the judge keeps what it read, pictures and all.
	var message struct {
		Message struct {
			Content []struct {
				Type   string `json:"type"`
				Text   string `json:"text"`
				Source struct {
					MediaType string `json:"media_type"`
					Data      string `json:"data"`
				} `json:"source"`
			} `json:"content"`
		} `json:"message"`
	}
	for name, content := range kept(t) {
		if strings.HasPrefix(name, "prompts/") {
			require.NoError(t, json.Unmarshal([]byte(content), &message))
		}
	}
	parts := message.Message.Content
	require.Len(t, parts, 3)
	assert.Contains(t, parts[0].Text, "+Hello, world.")
	assert.Equal(t, "shot.png", parts[1].Text)
	assert.Equal(t, "image/png", parts[2].Source.MediaType)
	assert.Equal(t, base64.StdEncoding.EncodeToString(picture), parts[2].Source.Data)
}

func TestJudgeOfWorkWithPicturesIsShownTheUsersGrades(t *testing.T) {
	record, history := session(t, asked...)
	// The user's rulings so far: on work that showed in pictures, on work that did not, and an answer not yet ruled on.
	ruled(t, history, map[string]string{
		"20261220T100000Z-AAAAAAAA": `"shows":true,"agrees":false,"words":"Too grey."`,
		"20261221T100000Z-BBBBBBBB": `"agrees":true,"words":"Thanks."`,
		"20261222T100000Z-CCCCCCCC": `"shows":true`,
	})
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("shot.png", drawn(t, 2), 0o600))

	call, denied := ask(t, record, "shot.png")

	require.Empty(t, denied)
	handed := call.Prompt
	_, fenced, found := strings.Cut(handed, "\nThe user's own grades of earlier changes that showed in pictures, newest "+
		"first, between two lines that read ")
	require.True(t, found)
	fence, graded, _ := strings.Cut(fenced, ":\n")
	// Only the ruling on work that showed is shown as a grade, with the user's words, between the prompt's markers.
	assert.True(t, strings.HasPrefix(graded, fence+"\n- The checklist: none\n"+
		"  The judge's answer: Your instructions were followed. The page is blue.\n"+
		"  The user did not take the work as done, and wrote: Too grey.\n"+fence+"\n"))
	assert.NotContains(t, handed, "Thanks.")
	// This answer is kept as one on work that showed.
	require.Empty(t, stop(t, record, handed, answered("Your instructions were followed.", followed), false))
	var shows []bool
	for name, content := range kept(t) {
		var answer struct {
			Session string `json:"session"`
			Shows   bool   `json:"shows"`
		}
		if strings.HasPrefix(name, "answers/") {
			require.NoError(t, json.Unmarshal([]byte(content), &answer))
		}
		if answer.Session == sessionID {
			shows = append(shows, answer.Shows)
		}
	}
	assert.Equal(t, []bool{true}, shows)
}

func TestJudgeRemovesAsksWhoseAgentNeverStopped(t *testing.T) {
	record, _ := session(t, asked...)
	repository(t)
	change(t, "hello.txt", "Hello, world.\n")
	asks := filepath.Join(os.Getenv("CLAUDE_PLUGIN_DATA"), "asks")
	require.NoError(t, os.MkdirAll(asks, 0o700))
	for name, age := range map[string]time.Duration{"old.json": 25 * time.Hour, "recent.json": time.Hour} {
		require.NoError(t, os.WriteFile(filepath.Join(asks, name), []byte("{}"), 0o600))
		require.NoError(t, os.Chtimes(filepath.Join(asks, name), time.Now().Add(-age), time.Now().Add(-age)))
	}

	_, denied := ask(t, record, ".")

	require.Empty(t, denied)
	assert.NoFileExists(t, filepath.Join(asks, "old.json"))
	assert.FileExists(t, filepath.Join(asks, "recent.json"))
}

func TestJudgeSaysWhenItCannotJudge(t *testing.T) {
	for _, test := range []struct {
		name string
		// prepare sets up the session and its work, and returns its record and its prompt.
		prepare func(t *testing.T) (string, string)
	}{
		{"a session with no record", func(t *testing.T) (string, string) {
			session(t, asked...)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			return filepath.Join(t.TempDir(), "missing.jsonl"), "."
		}},
		{"a record with nothing the user sent", func(t *testing.T) (string, string) {
			record, _ := session(t, `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"All done."}]}}`)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			return record, "."
		}},
		{"a hook run outside Claude Code", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			t.Setenv("CLAUDE_PLUGIN_DATA", "")
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			return record, "."
		}},
		{"a prompt that names nothing", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			return record, " \n"
		}},
		{"a prompt that tells the judge about the work", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			repository(t)
			change(t, "hello.txt", "Hello, world.\n")
			return record, "The greeting is done."
		}},
		{"a branch with no change", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			repository(t)
			return record, "."
		}},
		{"a folder outside git", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			t.Chdir(t.TempDir())
			return record, "."
		}},
		{"a diff larger than the judge reads", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			repository(t)
			require.NoError(t, os.WriteFile("large.txt", bytes.Repeat([]byte("Hello, world.\n"), judge.Limit/14+1), 0o600))
			return record, "."
		}},
		{"a picture larger than the judge reads", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			t.Chdir(t.TempDir())
			require.NoError(t, os.WriteFile("shot.png", drawn(t, judge.PictureSide+1), 0o600))
			return record, "shot.png"
		}},
		{"a named file that is not there", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			t.Chdir(t.TempDir())
			return record, "missing.md"
		}},
		{"a folder named among files", func(t *testing.T) (string, string) {
			record, _ := session(t, asked...)
			t.Chdir(t.TempDir())
			require.NoError(t, os.WriteFile("notes.md", []byte("Notes.\n"), 0o600))
			require.NoError(t, os.Mkdir("shots", 0o700))
			return record, "notes.md\nshots"
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			record, prompt := test.prepare(t)

			call, denied := ask(t, record, prompt)

			assert.Empty(t, call)
			assert.True(t, strings.HasPrefix(denied, "judge: "))
			asks, err := filepath.Glob(filepath.Join(os.Getenv("CLAUDE_PLUGIN_DATA"), "asks", "*"))
			require.NoError(t, err)
			assert.Empty(t, asks)
		})
	}
}

// started is the call of the Agent tool that starts the judge agent, as the hook leaves it.
type started struct {
	Prompt      string  `json:"prompt"`
	Description string  `json:"description"`
	Agent       string  `json:"subagent_type"`
	Model       *string `json:"model"`
}

// ask runs the judge's hook before a call that asks the judge agent about the work prompt names, from the current
// folder, with the user's commandments. It returns the call that starts the agent, or why the call is stopped.
func ask(t *testing.T, record, prompt string) (started, string) {
	t.Helper()
	principles := filepath.Join(t.TempDir(), "COMMANDMENTS.md")
	require.NoError(t, os.WriteFile(principles, []byte(commandments), 0o600))
	folder, err := os.Getwd()
	require.NoError(t, err)
	input, err := json.Marshal(map[string]any{
		"hook_event_name": "PreToolUse", "session_id": sessionID, "transcript_path": record, "cwd": folder,
		"tool_name": "Agent", "tool_input": map[string]any{
			"description": "Judge the greeting", "prompt": prompt, "subagent_type": "judge:judge", "model": "haiku",
		},
	})
	require.NoError(t, err)
	var out, errs bytes.Buffer
	code := judge.Run(t.Context(), []string{principles},
		judge.Options{Stdin: bytes.NewReader(input), Stdout: &out, Stderr: &errs})
	require.Equal(t, 0, code)
	require.Empty(t, errs.String())
	var output struct {
		Specific struct {
			Event    string  `json:"hookEventName"`
			Decision string  `json:"permissionDecision"`
			Reason   string  `json:"permissionDecisionReason"`
			Call     started `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &output))
	assert.Equal(t, "PreToolUse", output.Specific.Event)
	if output.Specific.Decision == "deny" {
		return started{}, output.Specific.Reason
	}
	return output.Specific.Call, ""
}

// stop runs the judge's hook when the judge agent that was given handed stops with answer, sent back once already when
// again is true. It returns what the agent is told when it is sent back, or nothing.
func stop(t *testing.T, record, handed, answer string, again bool) string {
	t.Helper()
	own := filepath.Join(t.TempDir(), "agent.jsonl")
	first, err := json.Marshal(map[string]any{"type": "user", "isSidechain": true,
		"message": map[string]any{"role": "user", "content": handed}})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(own, append(first, '\n'), 0o600))
	input, err := json.Marshal(map[string]any{
		"hook_event_name": "SubagentStop", "session_id": sessionID, "transcript_path": record, "agent_type": "judge:judge",
		"agent_transcript_path": own, "last_assistant_message": answer, "stop_hook_active": again,
	})
	require.NoError(t, err)
	var out, errs bytes.Buffer
	code := judge.Run(t.Context(), []string{"COMMANDMENTS.md"},
		judge.Options{Stdin: bytes.NewReader(input), Stdout: &out, Stderr: &errs})
	require.Equal(t, 0, code)
	require.Empty(t, errs.String())
	var output struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &output))
	if output.Decision != "block" {
		return ""
	}
	return output.Reason
}

// answered is the judge agent's answer with its first line, and its verdict in a fenced json block at the end.
func answered(first, verdict string) string {
	return first + "\nThe reason.\n\nFollowed: Greets the world\n\n```json\n" + verdict + "\n```\n"
}

// session writes a session's record, a line for each JSON value, and sets the judge up as the one installed from the
// user's dotfiles. It returns the record, and the empty history of the test's own that git reaches at its address.
func session(t *testing.T, lines ...string) (string, string) {
	t.Helper()
	record := filepath.Join(t.TempDir(), sessionID+".jsonl")
	require.NoError(t, os.WriteFile(record, []byte(strings.Join(lines, "\n")+"\n"), 0o600))
	t.Setenv("CLAUDE_PLUGIN_DATA", filepath.Join(t.TempDir(), "judge-dotfiles"))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	history := filepath.Join(t.TempDir(), "history.git")
	git(t, "", "init", "--quiet", "--bare", "--initial-branch", "main", history)
	alias(t, "https://github.com/smantic/judge-history", "file://"+history)
	return record, history
}

// said adds a line to the session's record, as when the user writes to it again.
func said(t *testing.T, record, line string) {
	t.Helper()
	file, err := os.OpenFile(record, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = file.WriteString(line + "\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())
}

// ruled puts the user's rulings in the history: for each id, the rest of an answer that passed with no checklist.
func ruled(t *testing.T, history string, rulings map[string]string) {
	t.Helper()
	clone := filepath.Join(t.TempDir(), "history")
	git(t, "", "clone", "--quiet", "file://"+history, clone)
	require.NoError(t, os.MkdirAll(filepath.Join(clone, "answers"), 0o700))
	verdict := `{"meets":true,"nothing_extra":true,"low_risk":true,"certain":true,"why":"The page is blue.","criteria":[]}`
	for name, rest := range rulings {
		answer := `{"session":"other","turns":1,"checklist":[],"verdict":` + verdict + `,"rules":"r",` + rest + `}`
		require.NoError(t, os.WriteFile(filepath.Join(clone, "answers", name+".json"), []byte(answer), 0o600))
	}
	git(t, clone, "add", "answers")
	git(t, clone, "-c", "user.name=t", "-c", "user.email=t@localhost", "commit", "--quiet", "-m", "Rulings")
	git(t, clone, "push", "--quiet", "origin", "HEAD:main")
}

// refused has the history run script before it takes a push, which it refuses when the script fails.
func refused(t *testing.T, history, script string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(history, "hooks", "pre-receive"), []byte("#!/bin/sh\n"+script), 0o700))
}

// alias has git reach address at base instead, in the git config of the test's own that session made.
func alias(t *testing.T, address, base string) {
	t.Helper()
	git(t, "", "config", "--file", os.Getenv("GIT_CONFIG_GLOBAL"), "--add", "url."+base+".insteadOf", address)
}

// kept is each file the judge's history holds, by its path, as any reader of the history sees it.
func kept(t *testing.T) map[string]string {
	t.Helper()
	clone := filepath.Join(t.TempDir(), "history")
	git(t, "", "clone", "--quiet", "https://github.com/smantic/judge-history", clone)
	files := map[string]string{}
	require.NoError(t, filepath.WalkDir(clone, func(name string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.Contains(name, string(filepath.Separator)+".git"+string(filepath.Separator)) {
			return err
		}
		content, err := os.ReadFile(name)
		relative, _ := filepath.Rel(clone, name)
		files[filepath.ToSlash(relative)] = string(content)
		return err
	}))
	return files
}

// earliest is the first answer the history keeps, and what the user said of it.
func earliest(t *testing.T, history map[string]string) struct {
	Agrees *bool  `json:"agrees"`
	Words  string `json:"words"`
} {
	t.Helper()
	var first struct {
		Agrees *bool  `json:"agrees"`
		Words  string `json:"words"`
	}
	var names []string
	for name := range history {
		if strings.HasPrefix(name, "answers/") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	require.NotEmpty(t, names)
	require.NoError(t, json.Unmarshal([]byte(history[names[0]]), &first))
	return first
}

// repository makes an origin of the user's own whose main branch holds hello.txt and notes.txt, clones it onto a branch
// named work and moves into the clone. It returns the origin.
func repository(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(name, "Tester")
	}
	for _, name := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(name, "tester@example.com")
	}
	origin, clone := filepath.Join(t.TempDir(), "origin.git"), filepath.Join(t.TempDir(), "clone")
	git(t, "", "init", "--quiet", "--bare", "--initial-branch", "main", origin)
	// The origin is the user's own repository on GitHub.
	alias(t, "https://github.com/smantic/work", "file://"+origin)
	git(t, "", "clone", "--quiet", "https://github.com/smantic/work", clone)
	t.Chdir(clone)
	require.NoError(t, os.WriteFile("hello.txt", []byte("Hello.\n"), 0o600))
	require.NoError(t, os.WriteFile("notes.txt", []byte("Notes.\n"), 0o600))
	git(t, "", "add", "hello.txt", "notes.txt")
	git(t, "", "commit", "--quiet", "-m", "Start")
	git(t, "", "push", "--quiet", "origin", "HEAD:main")
	git(t, "", "checkout", "--quiet", "-b", "work")
	return origin
}

// moved pushes a commit to origin's main branch, as when other work lands after a branch left it.
func moved(t *testing.T, origin string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	git(t, "", "clone", "--quiet", origin, other)
	require.NoError(t, os.WriteFile(filepath.Join(other, "main.txt"), []byte("The main branch moved on.\n"), 0o600))
	git(t, other, "add", "main.txt")
	git(t, other, "commit", "--quiet", "-m", "Move main on")
	git(t, other, "push", "--quiet", "origin", "main")
}

// change commits the file with this text on the branch checked out here.
func change(t *testing.T, name, text string) {
	t.Helper()
	require.NoError(t, os.WriteFile(name, []byte(text), 0o600))
	git(t, "", "add", name)
	git(t, "", "commit", "--quiet", "-m", "Change "+name)
}

// git runs git in dir, the current directory when it is empty, and fails the test if git does.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = dir
	printed, err := command.CombinedOutput()
	require.NoError(t, err, string(printed))
}

// drawn is a PNG picture as wide as given and one pixel high.
func drawn(t *testing.T, width int) []byte {
	t.Helper()
	var picture bytes.Buffer
	require.NoError(t, png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, width, 1))))
	return picture.Bytes()
}
