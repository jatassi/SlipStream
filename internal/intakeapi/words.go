package intakeapi

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine"
	"github.com/jatassi/slipstream/internal/works"
)

// refusals is what each refusal says to do.
var refusals = map[engine.Refusal]string{
	engine.NotV1:         "This file isn't a SlipStream v1 database. Choose slipstream.db from SlipStream v1's data folder.",
	engine.V1TooOld:      "This file is from an older version of SlipStream v1. Update SlipStream v1 to 0.10.1, start it once, then choose the file again.",
	engine.V1TooNew:      "This file is from a newer version of SlipStream v1 than SlipStream can read.",
	engine.V1Developer:   "This is SlipStream v1's developer mode database. Choose slipstream.db.",
	engine.WALWithoutSHM: "SlipStream v1 didn't close this file cleanly, so it can't be read without writing beside it. Start SlipStream v1 once, then choose the file again.",
	engine.Unreadable:    "SlipStream can't read this file on that Node. Check the path, and that the account SlipStream runs as can read it.",
}

// Describer names a Content Type's Works.
type Describer func(works.TypeID) (works.Description, bool)

func capital(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// words is a reason in a sentence, naming a kind with its type's nouns.
func words(r intake.Reason, describe Describer) string {
	a := r.Args
	nouns := func(t string) works.Noun {
		d, ok := describe(works.TypeID(t))
		if !ok {
			return works.Noun{One: t, Many: t}
		}
		return d.Work
	}
	source := func(t string) string {
		d, _ := describe(works.TypeID(t))
		return d.Source
	}
	switch r.Code {
	case intake.NoRecord:
		return fmt.Sprintf("%s has no %s %s.", source(a["type"]), nouns(a["type"]).One, a["key"])
	case intake.NoKey:
		return "SlipStream v1 has no id for this in its source."
	case intake.TypeOff:
		return capital(nouns(a["type"]).Many) + " are off. Turn them on in Kinds of media to bring these in."
	case intake.NoRoot:
		return fmt.Sprintf("No library root is chosen for %s.", a["path"])
	case intake.Slots:
		return "SlipStream keeps one file per Target in each Profile."
	case intake.Anime:
		return "Set Episode order to Absolute on the series to keep it."
	case intake.Provider:
		return fmt.Sprintf("SlipStream doesn't send to %s.", a["provider"])
	case intake.Client:
		return fmt.Sprintf("SlipStream doesn't connect to %s.", a["client"])
	case intake.ClientOff:
		return "Off in SlipStream v1."
	case intake.Field:
		return fmt.Sprintf("%s's %s has no counterpart and stays behind.", a["provider"], a["field"])
	case intake.WorkStays:
		return a["title"] + " stays behind, so its Request does too."
	case intake.NoPicks:
		return "None of what this Request asks for is in its record."
	case intake.NoSetting:
		return "SlipStream has no setting for this."
	case intake.FirstRun:
		return "You chose this in first setup."
	case intake.Range:
		return a["sentence"]
	case intake.Capped:
		return fmt.Sprintf("%s's limit of %s became 100, the most SlipStream allows.", a["person"], a["value"])
	case intake.Indexers:
		return "Add your indexers in Indexers."
	case intake.Plex:
		return "Connect Plex after setup. SlipStream v1's server is chosen for you."
	case intake.Left:
		return "You left this behind."
	case intake.BuiltInEmail:
		return "Each person's built-in Email replaces it."
	case intake.Failed:
		return strings.TrimSuffix(a["error"], ".") + ". Everything else came over."
	}
	return string(r.Code)
}
