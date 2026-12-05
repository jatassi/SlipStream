package conversions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/conversions/internal/plan"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

func (k CauseKey) String() string {
	out := string(k.Why) + "|" + string(k.Class) + "|" + k.Shape
	if k.Target != nil {
		out += "|" + k.Target.String()
	}
	return out
}

// opened is a cause a step's jobs fold into, with its jobs.
type opened struct {
	Cause
	jobs []ID
}

func foldCauses(s *snap, cs []plan.Cause) map[string]*opened {
	out := map[string]*opened{}
	for _, pc := range cs {
		row := s.rows[ID{UUID: pc.Job}]
		key := CauseKey{Why: pc.Why}
		if j := s.Jobs[s.at[row.ID]]; !j.Source.IsZero() {
			shape, class := j.Key.Stored()
			key.Class, key.Shape = encode.Class(class), shape
		}
		if pc.Why == plan.RunsElsewhere {
			key.Target = row.Target
		}
		o, ok := out[key.String()]
		if !ok {
			o = &opened{Cause: Cause{Key: key, Node: pc.Node}}
			out[key.String()] = o
		}
		o.Count++
		o.jobs = append(o.jobs, row.ID)
	}
	return out
}

// causes diffs the step's causes against the open ones, in tx: a new one
// opens and records No Node can convert once, one that stays keeps its
// count, and one gone closes.
func (c *Conversions) causes(ctx context.Context, tx *storage.Tx[storage.Library], s *snap, cs []plan.Cause) error {
	q := db.New(tx)
	now := foldCauses(s, cs)
	was, err := q.ListCauses(ctx)
	if err != nil {
		return fmt.Errorf("read the open causes: %w", err)
	}
	for _, w := range was {
		o, ok := now[w.Key]
		switch {
		case !ok:
			err = q.DeleteCause(ctx, w.Key)
		case int64(o.Count) != w.Count:
			err = q.SetCauseCount(ctx, db.SetCauseCountParams{Count: int64(o.Count), Key: w.Key})
		}
		if err != nil {
			return fmt.Errorf("store a cause: %w", err)
		}
		delete(now, w.Key)
	}
	keys := make([]string, 0, len(now))
	for k := range now {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	at := storage.FromTime(s.Now)
	for _, k := range keys {
		o := now[k]
		class, shape := string(o.Key.Class), o.Key.Shape
		row := db.InsertCauseParams{Key: k, Why: string(o.Key.Why), Count: int64(o.Count), OpenedAt: at, NotifiedAt: at, NodeID: value(o.Node), TargetID: value(o.Key.Target)}
		if class != "" {
			row.Class, row.Shape = &class, &shape
		}
		if err := q.InsertCause(ctx, row); err != nil {
			return fmt.Errorf("open a cause: %w", err)
		}
		if err := c.recordCause(ctx, tx, s, o); err != nil {
			return err
		}
	}
	return nil
}

func (c *Conversions) recordCause(ctx context.Context, tx *storage.Tx[storage.Library], s *snap, o *opened) error {
	var ws []works.WorkID
	var kinds []works.TypeID
	for _, id := range o.jobs {
		r := s.rows[id]
		if !slices.Contains(kinds, r.Type) {
			kinds = append(kinds, r.Type)
		}
		if !slices.Contains(ws, r.Work) {
			ws = append(ws, r.Work)
		}
	}
	noun := works.Noun{One: "Work", Many: "Works"}
	if len(kinds) == 1 {
		d, _ := c.cfg.Describe(kinds[0])
		noun = works.Noun{One: strings.ToLower(d.Work.One), Many: strings.ToLower(d.Work.Many)}
	}
	return NoNodeCanConvert.Record(ctx, tx, c.cfg.History, NoNodeFacts{
		Type: kinds[len(kinds)-1], Noun: noun, Works: len(ws), Words: causeWords(o.Cause, len(ws), s),
	})
}

// causeWords is a cause's sentence for n Works: why no Node can convert
// them and what to do.
func causeWords(c Cause, n int, s *snap) string {
	node := ""
	if c.Node != nil {
		node = s.names[*c.Node]
	}
	them, their := "them", "their"
	if n == 1 {
		them, their = "it", "its"
	}
	step := encode.Step("")
	if c.Key.Class == encode.ClassAny {
		step = encode.Step(c.Key.Shape)
	}
	switch c.Key.Why {
	case plan.NoHolder:
		if step != "" {
			return "No Node can adjust files. Give a Node the Converting Role on the Nodes page."
		}
		return "No Node has the Converting Role. Give the Role to a Node on the Nodes page."
	case plan.NoneOnline:
		return fmt.Sprintf("No Node with the Converting Role is online. SlipStream converts %s when one is back.", them)
	case plan.RunsElsewhere:
		t := s.goals[value(c.Key.Target)].Name
		return fmt.Sprintf("%s's Conversions run only on %s, which is offline. SlipStream converts %s when %s is back. To use another Node, change Run on in %s's Conversion settings.", t, node, them, node, t)
	case plan.ProcessorOff:
		return fmt.Sprintf("Only the processor can convert %s, and Use the processor when no GPU can is off on %s. Turn it on in %s's Converting section.", them, node, node)
	case plan.TestFailed:
		if step == encode.StepAdjustDV7 && s.noMKVMerge[*c.Node] {
			return fmt.Sprintf("%s has no MKVToolNix. Install MKVToolNix on %s to convert Dolby Vision Profile 7.", node, node)
		}
		return fmt.Sprintf("%s's test run failed. Rerun the test runs on %s.", node, node)
	case plan.ProofLost:
		return fmt.Sprintf("A Conversion failed on %s, so %s needs a new test run. Rerun the test runs on %s.", node, node, node)
	case plan.Lapsed:
		return fmt.Sprintf("%s is offline. SlipStream converts %s when %s is back.", node, them, node)
	case plan.Fits, plan.NoRole, plan.PinnedElsewhere, plan.FailedHere, plan.Untested, plan.Retesting:
	}
	switch step {
	case encode.StepAdjust:
		return "No Node can adjust files."
	case encode.StepAdjustDV7:
		return fmt.Sprintf("No Node can convert %s Dolby Vision Profile 7.", their)
	}
	return fmt.Sprintf("No Node with the Converting Role can convert %s.", them)
}

// Causes is the open causes of each of ts: those naming it, and those of
// its settings' shape.
func (c *Conversions) Causes(ctx context.Context, ts []targets.TargetID) (map[targets.TargetID][]Cause, error) {
	out := map[targets.TargetID][]Cause{}
	err := c.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		rows, err := db.New(r).ListCauses(ctx)
		if err != nil {
			return fmt.Errorf("read the open causes: %w", err)
		}
		goals, err := goalsOf(ctx, r)
		if err != nil {
			return err
		}
		for _, row := range rows {
			cause := causeOf(row)
			for _, t := range ts {
				if g, ok := goals[t]; ok && cause.names(g) {
					out[t] = append(out[t], cause)
				}
			}
		}
		return nil
	})
	return out, err
}

// names is whether c is one of t's: it names t, or t converts or adjusts
// and c has no key or t's.
func (c Cause) names(t targets.Target) bool {
	switch {
	case c.Key.Target != nil:
		return *c.Key.Target == t.ID
	case c.Key.Shape == "":
		return t.Conversion != nil || t.Steps != nil
	case c.Key.Class == encode.ClassAny:
		return t.Steps != nil
	}
	return t.Conversion != nil && c.Key.Shape == t.Conversion.Settings.Shape().String()
}

func causeOf(row db.ConversionsCause) Cause {
	c := Cause{Key: CauseKey{Why: Why(row.Why), Target: some(row.TargetID)}, Count: int(row.Count), Node: some(row.NodeID), Notified: row.NotifiedAt.Time()}
	if row.Class != nil {
		c.Key.Class, c.Key.Shape = encode.Class(*row.Class), *row.Shape
	}
	return c
}
