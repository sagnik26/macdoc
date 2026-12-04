package cli

import (
	"errors"
	"strings"
	"time"

	"github.com/sagnik26/macdoc/internal/ask"
)

// askName is who answers on the /ask page: Dr. Mac, macdoc's small doctor,
// speaking for Apple's on-device model.
const askName = "Dr. Mac"

// mood is how Dr. Mac looks: it follows what the answer is waiting on.
type mood int

const (
	moodIdle     mood = iota // the answer is in, or nothing has been asked
	moodScanning             // the scan before the answer: eyes look left and right
	moodLooking              // a step other than the model is running
	moodThinking             // the model is writing, or nothing is running yet
	moodHappy                // a step just ended well
	moodWorried              // a step failed, or the answer is an error
	moodAsleep               // the on-device model can't be used
)

// drMacMirror is the doctor's head mirror, drawn left of the face.
const drMacMirror = "◎"

// drMacFaces are the frames of each mood, played in turn. Every frame is
// padded to the same width, so the label never shifts as it animates. Only
// characters a terminal draws one column wide are used: no emoji.
var drMacFaces = map[mood][]string{
	moodIdle:     {"(•‿•)"},
	moodScanning: {"(•_• )", "( •_•)"},
	moodLooking:  {"(•-•)", "(•-•)", "(•-•)", "(-_-)"},
	moodThinking: {"(•_•)", "(•_•)", "(-_-)", "(-_-)"},
	moodHappy:    {"(^‿^)"},
	moodWorried:  {"(•~•)"},
	moodAsleep:   {"(-_-)z"},
}

// drMacWidth is the width every frame is padded to.
var drMacWidth = func() int {
	w := 0
	for _, fs := range drMacFaces {
		for _, f := range fs {
			w = max(w, len([]rune(f)))
		}
	}
	return w
}()

const (
	drMacFrame = 350 * time.Millisecond // how long each frame shows
	drMacSmile = 600 * time.Millisecond // how long a smile lasts after a step ends
)

// DrMacFrames returns every frame of Dr. Mac as it is drawn, mirror
// included, for tests that check they are all the same width.
func DrMacFrames() []string {
	var out []string
	for _, fs := range drMacFaces {
		for _, f := range fs {
			out = append(out, drMacMirror+padFace(f))
		}
	}
	return out
}

func padFace(f string) string {
	return f + strings.Repeat(" ", drMacWidth-len([]rune(f)))
}

// turnMood is the mood that fits turn at now. A nil turn is the empty chat.
func turnMood(turn *askTurn, now time.Time) mood {
	switch {
	case turn == nil:
		return moodIdle
	case turn.done && turn.err != nil:
		var u *ask.UnavailableError
		if errors.As(turn.err, &u) {
			return moodAsleep
		}
		return moodWorried
	case turn.done:
		return moodIdle
	case turn.scanning:
		return moodScanning
	}
	return stepMood(turn.steps, now)
}

// stepMood is the mood for a turn still waiting, from its steps.
func stepMood(steps []turnStep, now time.Time) mood {
	for _, s := range steps {
		if s.Done && s.Failed {
			return moodWorried
		}
	}
	for _, s := range steps {
		if !s.Done {
			if s.Key == "model" {
				return moodThinking
			}
			return moodLooking
		}
	}
	if n := len(steps); n > 0 && now.Sub(steps[n-1].end) < drMacSmile {
		return moodHappy
	}
	return moodThinking
}

// drMac draws Dr. Mac for turn: the pink head mirror and the face for its
// mood, animated from the clock (the spinner's tick repaints it). A plain
// theme gets the first frame and no color, so it never changes between runs.
func (m TuiModel) drMac(turn *askTurn) string {
	t, now := m.t, time.Now()
	md := turnMood(turn, now)
	frames := drMacFaces[md]
	face := frames[0]
	if t.color && len(frames) > 1 && turn != nil {
		face = frames[int(now.Sub(turn.started)/drMacFrame)%len(frames)]
	}
	fc := colBrand
	switch md {
	case moodHappy:
		fc = colGreen
	case moodWorried, moodAsleep:
		fc = colYellow
	}
	return t.fg(colMirror).Render(drMacMirror) + t.fg(fc).Bold(t.color).Render(padFace(face))
}

// FaceOf returns the face Dr. Mac shows for a mood name, unpadded, for tests:
// idle, scanning, looking, thinking, happy, worried or asleep.
func FaceOf(name string) string {
	m := map[string]mood{"idle": moodIdle, "scanning": moodScanning, "looking": moodLooking, "thinking": moodThinking,
		"happy": moodHappy, "worried": moodWorried, "asleep": moodAsleep}[name]
	return drMacFaces[m][0]
}
