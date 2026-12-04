package targetsapi

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
)

// steps is a Target's After download choices on the wire.
type steps struct {
	Container      string  `json:"container" enum:"keep,mkv,mp4" doc:"keep leaves the container as downloaded, except one that can't hold the added tracks"`
	DropLanguages  bool    `json:"dropLanguages" doc:"Drop audio in languages the Target's Audio language filter refuses"`
	DropCommentary bool    `json:"dropCommentary"`
	AddStereo      bool    `json:"addStereo" doc:"Add a stereo track at an even loudness"`
	AddAC3         bool    `json:"addAc3" doc:"Add a 5.1 Dolby Digital track when the main track is surround and its language has no Dolby Digital surround track"`
	DV7To81        bool    `json:"dolbyVision7To81" doc:"Convert Dolby Vision Profile 7 to Profile 8.1"`
	LoudnessLUFS   float64 `json:"loudnessLufs" minimum:"-70" maximum:"-5" doc:"The stereo track's loudness target, in LUFS"`
	TruePeakDB     float64 `json:"truePeakDb" minimum:"-9" maximum:"0" doc:"The stereo track's true peak limit, in dBTP"`
	LoudnessRange  float64 `json:"loudnessRange" minimum:"1" maximum:"50" doc:"The stereo track's loudness range, in LU"`
	StereoKbps     int     `json:"stereoKbps" minimum:"96" maximum:"320"`
	AC3Kbps        int     `json:"ac3Kbps" minimum:"192" maximum:"640"`
	RunOnNodeID    *string `json:"runOnNodeId" format:"uuid" doc:"The one Node its files are adjusted on; null for any Node that can"`
}

type advice struct {
	Works                int     `json:"works" minimum:"0" doc:"Works with a file filling the Target"`
	SurroundOnlyLossless int     `json:"surroundOnlyLossless" minimum:"0" doc:"Of those, Works whose only surround tracks are TrueHD or DTS"`
	TranscodedPlays      *int    `json:"transcodedPlays" minimum:"0" doc:"Plays of its files in the last 30 days that transcoded for audio; null with no Media Server"`
	Suggest              *string `json:"suggest" enum:"ac3,stereo" doc:"The added track that would help; null for none"`
}

type stepsView struct {
	Advice          advice            `json:"advice"`
	StaysMKV        int               `json:"staysMkv" minimum:"0" doc:"Works whose files stay MKV when MP4 is chosen"`
	OlderFiles      int               `json:"olderFiles" minimum:"0" doc:"Files adjusted by older choices"`
	NotAdjusted     int               `json:"notAdjusted" minimum:"0" doc:"Works whose files the choices would change and that aren't adjusted"`
	AdjustedFiles   int               `json:"adjustedFiles" minimum:"0" doc:"Files SlipStream adjusted"`
	NoNode          bool              `json:"noNode" doc:"No online Node has the Converting Role"`
	MKVMergeMissing []mkvmergeMissing `json:"mkvmergeMissing" nullable:"false" doc:"Online Nodes with the Converting Role whose Dolby Vision Profile 7 test run found no MKVToolNix"`
	DV7Proved       bool              `json:"dolbyVision7Proved" doc:"An online Node with the Converting Role has proved converting Dolby Vision Profile 7 to Profile 8.1"`
}

// mkvmergeMissing is a Node that needs MKVToolNix installed to convert
// Dolby Vision Profile 7.
type mkvmergeMissing struct {
	NodeID string `json:"nodeId" format:"uuid"`
	Name   string `json:"name"`
	OS     string `json:"os" doc:"The Node's operating system as Go names it, such as linux, darwin or windows; empty while its link is down"`
}

func stepsOf(s *targets.Steps) api.Nullable[steps] {
	if s == nil {
		return api.Nullable[steps]{}
	}
	out := steps{
		Container: string(s.Container), DropLanguages: s.DropLanguages, DropCommentary: s.DropCommentary, AddStereo: s.AddStereo,
		AddAC3: s.AddAC3, DV7To81: s.DV7To81, LoudnessLUFS: s.Loudness.LUFS, TruePeakDB: s.Loudness.TruePeak, LoudnessRange: s.Loudness.Range,
		StereoKbps: s.StereoKbps, AC3Kbps: s.AC3Kbps,
	}
	if s.RunOn != nil {
		out.RunOnNodeID = new(s.RunOn.String())
	}
	return api.Some(out)
}

var stepsRunOnRefused = api.Invalid.On("steps.runOnNodeId", "That Node doesn't have the Converting Role. Choose a Node with the Role, or Any Node that can.")

// stepsSpecOf parses a body's After download choices.
func stepsSpecOf(in *steps) (*encode.Steps, *role.NodeID, error) {
	if in == nil {
		return nil, nil, nil
	}
	s := &encode.Steps{
		Container: encode.StepsContainer(in.Container), DropLanguages: in.DropLanguages, DropCommentary: in.DropCommentary,
		AddStereo: in.AddStereo, AddAC3: in.AddAC3, DV7To81: in.DV7To81,
		Loudness:   encode.Loudness{LUFS: in.LoudnessLUFS, TruePeak: in.TruePeakDB, Range: in.LoudnessRange},
		StereoKbps: in.StereoKbps, AC3Kbps: in.AC3Kbps,
	}
	if in.RunOnNodeID == nil {
		return s, nil, nil
	}
	u, err := storage.ParseUUID(*in.RunOnNodeID)
	if err != nil {
		return nil, nil, stepsRunOnRefused
	}
	return s, &role.NodeID{UUID: u}, nil
}

func checkStepsRunOn(g Goals, n *role.NodeID) error {
	if n == nil || roster(g).Holds(role.Converting, *n) {
		return nil
	}
	return stepsRunOnRefused
}

// stepsViewsOf is what each of ts's choices do to the files filling it.
func stepsViewsOf(ctx context.Context, g Goals, ts []targets.Target) (map[targets.TargetID]stepsView, error) {
	vs, err := converts(g).StepsViews(ctx, ts)
	if err != nil {
		return nil, err
	}
	out := make(map[targets.TargetID]stepsView, len(ts))
	if len(ts) == 0 {
		return out, nil
	}
	missing, err := missingOf(ctx, g, vs[ts[0].ID].MKVMergeMissing)
	if err != nil {
		return nil, err
	}
	ms, hasServers := g.MediaServers()
	for _, t := range ts {
		v := vs[t.ID]
		var plays *int
		if hasServers {
			n, err := ms.AudioTranscodes(ctx, t.ID, time.Now().Add(-30*24*time.Hour))
			if err != nil {
				return nil, err
			}
			plays = &n
		}
		out[t.ID] = stepsView{
			Advice: adviceOf(v, plays), StaysMKV: v.StaysMKV, OlderFiles: v.Older, NotAdjusted: v.NotAdjusted,
			AdjustedFiles: v.Adjusted, NoNode: v.NoNode, MKVMergeMissing: missing, DV7Proved: v.DV7Proved,
		}
	}
	return out, nil
}

// missingOf names each of ns with its operating system.
func missingOf(ctx context.Context, g Goals, ns []role.NodeID) ([]mkvmergeMissing, error) {
	out := make([]mkvmergeMissing, len(ns))
	for i, id := range ns {
		n, err := roster(g).Get(ctx, id)
		if err != nil {
			return nil, err
		}
		out[i] = mkvmergeMissing{NodeID: id.String(), Name: n.Name}
		if n.Build != nil {
			out[i].OS = n.Build.OS
		}
	}
	return out, nil
}

// adviceOf suggests the AC-3 track while some Works' only surround is
// TrueHD or DTS, else the stereo track while plays transcoded for audio.
func adviceOf(v conversions.StepsView, plays *int) advice {
	out := advice{Works: v.Works, SurroundOnlyLossless: v.SurroundOnlyLossless, TranscodedPlays: plays}
	switch {
	case v.SurroundOnlyLossless > 0:
		out.Suggest = new(string(encode.AddAC3))
	case plays != nil && *plays > 0:
		out.Suggest = new(string(encode.AddStereo))
	}
	return out
}
