package encode_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
)

func pick[T any](r *rand.Rand, from ...T) T { return from[r.IntN(len(from))] }

func some[T any](r *rand.Rand, from ...T) []T {
	var out []T
	for _, v := range from {
		if r.IntN(3) == 0 {
			out = append(out, v)
		}
	}
	return out
}

func generated(r *rand.Rand) (encode.Steps, encode.Source, encode.Keep, release.Language) {
	s := encode.DefaultSteps()
	s.Container = pick(r, encode.StepsKeep, encode.StepsMKV, encode.StepsMP4)
	s.DropLanguages, s.DropCommentary, s.AddStereo, s.AddAC3, s.DV7To81 = r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(2) == 0, r.IntN(2) == 0
	src := encode.Source{
		Container: pick(r, "matroska,webm", "mov,mp4,m4a,3gp,3g2,mj2", "avi"),
		Length:    time.Duration(r.IntN(7200)+1) * time.Second, Size: r.Int64N(1 << 36),
		VideoCodec: "hevc", Attachments: pick(r, 0, 0, 2),
	}
	if r.IntN(3) == 0 {
		src.DolbyVision = &media.DolbyVision{Profile: pick(r, 5, 7, 8)}
	}
	for i := range r.IntN(6) {
		title := pick(r, "", "", "Main", "Director's Commentary", "Kommentar", "Commento del regista", encode.StereoTitle, encode.AC3Title)
		src.Audio = append(src.Audio, encode.Track{
			Index: i, Codec: pick(r, "truehd", "dts", "ac3", "eac3", "aac", "flac"), Channels: pick(r, 2, 6, 8),
			Language: pick[release.Language](r, "", "en", "fr", "de", "ja"), Title: title, Default: r.IntN(3) == 0,
			Comment: r.IntN(5) == 0, Added: title == encode.StereoTitle || title == encode.AC3Title || r.IntN(10) == 0,
		})
	}
	for i := range r.IntN(3) {
		src.Subtitles = append(src.Subtitles, encode.Subtitle{Index: i, Codec: "subrip", Language: "en", Picture: r.IntN(3) == 0})
	}
	k := encode.Keep{Only: some[release.Language](r, "en", "ja", release.Original), Not: some[release.Language](r, "fr", "de", release.Original)}
	return s, src, k, pick[release.Language](r, "", "en", "fr")
}

// after is the stored record of the file a makes from src, read back the
// way the Controller reads a file it holds.
func after(a encode.Adjusted, src encode.Source) encode.Source {
	r := media.Record{Container: map[encode.Container]string{encode.MKV: "matroska,webm", encode.MP4: "mov,mp4,m4a,3gp,3g2,mj2"}[a.Container]}
	for _, t := range src.Audio {
		if slices.Contains(a.Keep, t.Index) {
			r.Audio = append(r.Audio, media.Audio{Codec: t.Codec, Channels: t.Channels, Language: t.Language, Title: t.Title, Default: t.Default})
		}
	}
	for _, x := range a.Adds {
		r.Audio = append(r.Audio, media.Audio{Codec: map[encode.AddKind]string{encode.AddStereo: "aac", encode.AddAC3: "ac3"}[x.Kind], Channels: x.Channels, Language: x.Language, Title: x.Title})
	}
	out := encode.SourceOf(r, src.Size)
	out.DolbyVision = src.DolbyVision
	if a.ConvertDV {
		out.DolbyVision = &media.DolbyVision{Profile: 8, Compatibility: 1}
	}
	return out
}

func commentary(t encode.Track) bool { return t.Comment || encode.Commentary(t.Title) }

func dolbySurround(t encode.Track) bool {
	return t.Channels > 2 && (t.Codec == "ac3" || t.Codec == "eac3")
}

type draw struct {
	s        encode.Steps
	src      encode.Source
	k        encode.Keep
	original release.Language
	a        encode.Adjusted
}

func TestAdjustProperty(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 5)) //nolint:gosec // a fixed draw the test replays
	for n := range 5000 {
		var d draw
		d.s, d.src, d.k, d.original = generated(r)
		d.a = encode.Adjust(d.s, d.src, d.k, d.original)
		kept, err := d.drops()
		for _, check := range []func([]encode.Track) error{d.adds, d.container, d.again} {
			if err == nil {
				err = check(kept)
			}
		}
		if err != nil {
			t.Fatalf("draw %d: steps %+v, source %+v, keep %+v, original %q: %v\nadjusted %+v", n, d.s, d.src, d.k, d.original, err, d.a)
		}
	}
}

func (d draw) drops() ([]encode.Track, error) {
	why := map[int]encode.DropWhy{}
	for _, x := range d.a.Drops {
		why[x.Track] = x.Why
	}
	var kept []encode.Track
	for _, tr := range d.src.Audio {
		w, dropped := why[tr.Index]
		inLanguage := !d.s.DropLanguages || d.k.Keeps(tr.Language, d.original)
		switch {
		case dropped == slices.Contains(d.a.Keep, tr.Index):
			return nil, fmt.Errorf("track %d is kept and dropped, or neither", tr.Index)
		case tr.Added && w != encode.DropAdded:
			return nil, fmt.Errorf("SlipStream's track %d isn't dropped as added", tr.Index)
		case w == encode.DropLanguage && inLanguage:
			return nil, fmt.Errorf("track %d is dropped for its language", tr.Index)
		case w == encode.DropCommentary && (!d.s.DropCommentary || !commentary(tr)):
			return nil, fmt.Errorf("track %d is dropped as commentary", tr.Index)
		case !dropped && (!inLanguage || d.s.DropCommentary && commentary(tr)):
			return nil, fmt.Errorf("track %d is kept", tr.Index)
		}
		if !dropped {
			kept = append(kept, tr)
		}
	}
	return kept, nil
}

func (d draw) adds(kept []encode.Track) error {
	i := slices.IndexFunc(kept, func(tr encode.Track) bool { return tr.Index == d.a.Main })
	if (i < 0) != (len(kept) == 0) {
		return fmt.Errorf("main %d among %d kept tracks", d.a.Main, len(kept))
	}
	var kinds []encode.AddKind
	for _, x := range d.a.Adds {
		main := kept[i]
		ac3 := x.Kind == encode.AddAC3 && x.Channels == 6 && x.Downmix == (main.Channels > 6) && x.Title == encode.AC3Title && x.Kbps == d.s.AC3Kbps
		stereo := x.Kind == encode.AddStereo && x.Channels == 2 && x.Title == encode.StereoTitle && x.Kbps == d.s.StereoKbps
		if slices.Contains(kinds, x.Kind) || x.From != d.a.Main || x.Language != main.Language || !ac3 && !stereo {
			return fmt.Errorf("add %+v from %+v", x, main)
		}
		kinds = append(kinds, x.Kind)
	}
	wantStereo := d.s.AddStereo && i >= 0
	wantAC3 := d.s.AddAC3 && i >= 0 && kept[i].Channels > 2 &&
		!slices.ContainsFunc(kept, func(tr encode.Track) bool { return tr.Language == kept[i].Language && dolbySurround(tr) })
	if slices.Contains(kinds, encode.AddStereo) != wantStereo || slices.Contains(kinds, encode.AddAC3) != wantAC3 {
		return fmt.Errorf("adds %v, want stereo %t and AC-3 %t", kinds, wantStereo, wantAC3)
	}
	return nil
}

func (d draw) container(kept []encode.Track) error {
	s, src, a := d.s, d.src, d.a
	mp4Asked := s.Container == encode.StepsMP4 || s.Container == encode.StepsKeep && src.Container == "mov,mp4,m4a,3gp,3g2,mj2"
	var stays []encode.Stay
	for _, c := range []struct {
		stay encode.Stay
		ok   bool
	}{
		{encode.StayTrueHD, slices.ContainsFunc(kept, func(tr encode.Track) bool { return tr.Codec == "truehd" })},
		{encode.StayDTS, slices.ContainsFunc(kept, func(tr encode.Track) bool { return tr.Codec == "dts" })},
		{encode.StayPictureSubtitles, slices.ContainsFunc(src.Subtitles, func(st encode.Subtitle) bool { return st.Picture })},
		{encode.StayDolbyVision7, src.DolbyVision != nil && src.DolbyVision.Profile == 7 && !s.DV7To81},
		{encode.StayAttachments, src.Attachments > 0},
	} {
		if mp4Asked && c.ok {
			stays = append(stays, c.stay)
		}
	}
	want := map[bool]encode.Container{true: encode.MP4, false: encode.MKV}[mp4Asked && len(stays) == 0]
	convert := s.DV7To81 && src.DolbyVision != nil && src.DolbyVision.Profile == 7
	untouched := !s.Any() && src.Container == "matroska,webm" && !slices.ContainsFunc(src.Audio, func(tr encode.Track) bool { return tr.Added })
	changed := len(a.Drops) > 0 || len(a.Adds) > 0 || a.ConvertDV
	switch {
	case !slices.Equal(a.Stays, stays):
		return fmt.Errorf("stays %v, want %v", a.Stays, stays)
	case a.Container != want:
		return fmt.Errorf("container %q, want %q", a.Container, want)
	case a.ConvertDV != convert:
		return fmt.Errorf("ConvertDV %t, want %t", a.ConvertDV, convert)
	case len(a.Subtitles) != len(src.Subtitles):
		return fmt.Errorf("subtitles %v of %d", a.Subtitles, len(src.Subtitles))
	case untouched && a.Changes(src), changed && !a.Changes(src):
		return fmt.Errorf("changes %t", a.Changes(src))
	}
	return nil
}

func (d draw) again(_ []encode.Track) error {
	again := encode.Adjust(d.s, after(d.a, d.src), d.k, d.original)
	strip := func(adds []encode.Add) []encode.Add {
		out := slices.Clone(adds)
		for j := range out {
			out[j].From = 0
		}
		return out
	}
	if len(again.Keep) != len(d.a.Keep) || !slices.Equal(strip(again.Adds), strip(d.a.Adds)) {
		return fmt.Errorf("adjusting the adjusted file makes %+v", again)
	}
	return nil
}

func TestAdjustMainTrack(t *testing.T) {
	cases := []struct {
		name     string
		audio    []encode.Track
		original release.Language
		want     int
	}{
		{"the default track in the original language", []encode.Track{
			{Index: 0, Language: "fr", Default: true}, {Index: 1, Language: "en"}, {Index: 2, Language: "en", Default: true},
		}, "en", 2},
		{"the first track in the original language", []encode.Track{
			{Index: 0, Language: "fr", Default: true}, {Index: 1, Language: "en"}, {Index: 2, Language: "en"},
		}, "en", 1},
		{"the first kept track", []encode.Track{{Index: 0, Language: "fr"}, {Index: 1, Language: "de", Default: true}}, "en", 0},
		{"an unknown original", []encode.Track{{Index: 0}, {Index: 1, Language: "de", Default: true}}, "", 0},
		{"the original language's track dropped as commentary", []encode.Track{
			{Index: 0, Language: "en", Default: true, Comment: true}, {Index: 1, Language: "fr"},
		}, "en", 1},
		{"SlipStream's own track", []encode.Track{{Index: 0, Language: "en", Title: encode.StereoTitle, Added: true}, {Index: 1, Language: "fr"}}, "en", 1},
		{"no track kept", []encode.Track{{Index: 0, Language: "en", Comment: true}}, "en", -1},
	}
	for _, c := range cases {
		s := encode.DefaultSteps()
		s.DropCommentary = true
		if got := encode.Adjust(s, encode.Source{Audio: c.audio}, encode.Keep{}, c.original).Main; got != c.want {
			t.Errorf("%s: main %d, want %d", c.name, got, c.want)
		}
	}
}

func TestAdjustAC3(t *testing.T) {
	en := func(codec string, channels int) encode.Track {
		return encode.Track{Codec: codec, Channels: channels, Language: "en", Default: true}
	}
	fr := func(codec string, channels int) encode.Track {
		return encode.Track{Codec: codec, Channels: channels, Language: "fr"}
	}
	cases := []struct {
		name    string
		audio   []encode.Track
		want    bool
		downmix bool
	}{
		{"a DTS main track alone", []encode.Track{en("dts", 6)}, true, false},
		{"a French AC-3 dub beside an English DTS main track", []encode.Track{en("dts", 6), fr("ac3", 6)}, true, false},
		{"a TrueHD 7.1 main track", []encode.Track{en("truehd", 8)}, true, true},
		{"an English E-AC-3 surround track beside the main track", []encode.Track{en("truehd", 8), fr("aac", 2), {Codec: "eac3", Channels: 6, Language: "en"}}, false, false},
		{"an English AC-3 surround main track", []encode.Track{en("ac3", 6)}, false, false},
		{"an English AC-3 stereo track beside the main track", []encode.Track{en("dts", 6), {Codec: "ac3", Channels: 2, Language: "en"}}, true, false},
		{"a stereo main track", []encode.Track{en("aac", 2), fr("dts", 6)}, false, false},
	}
	for _, c := range cases {
		for i := range c.audio {
			c.audio[i].Index = i
		}
		s := encode.DefaultSteps()
		s.AddAC3 = true
		a := encode.Adjust(s, encode.Source{Audio: c.audio}, encode.Keep{}, "en")
		i := slices.IndexFunc(a.Adds, func(x encode.Add) bool { return x.Kind == encode.AddAC3 })
		if (i >= 0) != c.want || i >= 0 && (a.Adds[i].Downmix != c.downmix || a.Adds[i].From != 0) {
			t.Errorf("%s adds %+v, want an AC-3 track %t with downmix %t", c.name, a.Adds, c.want, c.downmix)
		}
	}
}

func TestAdjustDid(t *testing.T) {
	const length = 2 * time.Hour
	heat := encode.Source{
		Container: "matroska,webm", Length: length, Size: 60 << 30,
		Audio: []encode.Track{
			{Index: 0, Codec: "truehd", Channels: 8, Language: "en", Default: true},
			{Index: 1, Codec: "ac3", Channels: 6, Language: "fr"},
			{Index: 2, Codec: "dts", Channels: 6, Language: "de"},
			{Index: 3, Codec: "ac3", Channels: 2, Language: "en", Title: "Commentary by Michael Mann"},
			{Index: 4, Codec: "ac3", Channels: 2, Language: "en", Comment: true},
		},
	}
	westworld := encode.Source{
		Container: "matroska,webm", Length: time.Hour, Size: 18 << 30, DolbyVision: &media.DolbyVision{Profile: 7, Level: 6, Compatibility: 6},
		Audio: []encode.Track{{Index: 0, Codec: "truehd", Channels: 8, Language: "en", Default: true}, {Index: 1, Codec: "aac", Channels: 2, Language: "en"}},
	}
	every := encode.DefaultSteps()
	every.Container, every.DropLanguages, every.DropCommentary, every.AddStereo, every.AddAC3 = encode.StepsMP4, true, true, true, true
	dv := encode.DefaultSteps()
	dv.Container, dv.DropLanguages, dv.DV7To81 = encode.StepsMP4, true, true
	cases := []struct {
		name  string
		s     encode.Steps
		src   encode.Source
		keep  encode.Keep
		did   encode.Did
		bytes int64
		work  int64
	}{
		{"Heat, every choice on", every, heat, only("en", "ja"), encode.Did{
			Container: encode.MKV, DroppedLanguages: []release.Language{"fr", "de"}, DroppedCommentary: 2,
			Added: []encode.AddKind{encode.AddStereo, encode.AddAC3}, Stays: []encode.Stay{encode.StayTrueHD},
		}, 60<<30 + (192+640)*1000/8*7200, 0},
		{"Westworld, Profile 7 to MP4 keeping its TrueHD", dv, westworld, encode.Keep{}, encode.Did{
			Container: encode.MKV, DroppedLanguages: []release.Language{}, Added: []encode.AddKind{}, DolbyVision: true,
			Stays: []encode.Stay{encode.StayTrueHD},
		}, 18 << 30, 2 * 18 << 30},
		{"Westworld's stereo track to MP4", dv, encode.Source{Container: westworld.Container, Size: westworld.Size, DolbyVision: westworld.DolbyVision, Audio: westworld.Audio[1:]},
			encode.Keep{}, encode.Did{
				Container: encode.MP4, ContainerChanged: true, DroppedLanguages: []release.Language{}, Added: []encode.AddKind{}, DolbyVision: true,
				Stays: []encode.Stay{},
			}, 18 << 30, 2 * 18 << 30},
	}
	for _, c := range cases {
		a := encode.Adjust(c.s, c.src, c.keep, "en")
		if got := a.Did(); !reflect.DeepEqual(got, c.did) {
			t.Errorf("%s did %+v, want %+v", c.name, got, c.did)
		}
		if got := a.AdjustBytes(c.src, c.s); got != c.bytes {
			t.Errorf("%s needs %d bytes, want %d", c.name, got, c.bytes)
		}
		if got := a.WorkBytes(c.src); got != c.work {
			t.Errorf("%s works in %d bytes, want %d", c.name, got, c.work)
		}
	}
}

func TestSurroundOnlyLossless(t *testing.T) {
	cases := []struct {
		name  string
		audio []encode.Track
		want  bool
	}{
		{"TrueHD and a stereo track", []encode.Track{{Codec: "truehd", Channels: 8}, {Codec: "aac", Channels: 2}}, true},
		{"DTS beside AC-3 surround", []encode.Track{{Codec: "dts", Channels: 6}, {Codec: "ac3", Channels: 6}}, false},
		{"stereo only", []encode.Track{{Codec: "aac", Channels: 2}}, false},
	}
	for _, c := range cases {
		if got := encode.SurroundOnlyLossless(encode.Source{Audio: c.audio}); got != c.want {
			t.Errorf("%s: %t, want %t", c.name, got, c.want)
		}
	}
}

func TestStepsValidate(t *testing.T) {
	cases := []struct {
		name    string
		edit    func(s *encode.Steps)
		refused string
	}{
		{"the defaults", func(*encode.Steps) {}, ""},
		{"every bound", func(s *encode.Steps) {
			s.Container, s.Loudness, s.StereoKbps, s.AC3Kbps = encode.StepsMP4, encode.Loudness{LUFS: -70, TruePeak: 0, Range: 50}, 320, 192
		}, ""},
		{"an unknown container", func(s *encode.Steps) { s.Container = "avi" }, "Container"},
		{"a loudness target above -5", func(s *encode.Steps) { s.Loudness.LUFS = -4.9 }, "Loudness.LUFS"},
		{"a true peak above 0", func(s *encode.Steps) { s.Loudness.TruePeak = 0.1 }, "Loudness.TruePeak"},
		{"a loudness range below 1", func(s *encode.Steps) { s.Loudness.Range = 0.5 }, "Loudness.Range"},
		{"a stereo bitrate below 96", func(s *encode.Steps) { s.StereoKbps = 95 }, "StereoKbps"},
		{"a Dolby Digital bitrate above 640", func(s *encode.Steps) { s.AC3Kbps = 641 }, "AC3Kbps"},
	}
	for _, c := range cases {
		s := encode.DefaultSteps()
		c.edit(&s)
		field := ""
		if fe, ok := errors.AsType[*encode.FieldError](s.Validate()); ok {
			field = fe.Field
		}
		if field != c.refused {
			t.Errorf("%s refused %q, want %q", c.name, field, c.refused)
		}
	}
}

func TestParseKey(t *testing.T) {
	keys := []encode.Key{
		{Shape: encode.Shape{Codec: encode.H264, Depth: 8, Range: encode.SDR, Curve: encode.BT2390}, Class: encode.ClassH264x8},
		{Shape: encode.Shape{Codec: encode.HEVC, Depth: 10, Range: encode.HDR10, KeepDV: true, Curve: encode.Hable}, Class: encode.ClassDV81},
		{Class: encode.ClassAny, Step: encode.StepAdjust},
		{Class: encode.ClassAny, Step: encode.StepAdjustDV7},
	}
	for _, k := range keys {
		got, err := encode.ParseKey(k.Stored())
		if err != nil || got != k {
			t.Errorf("ParseKey(%+v.Stored()) = %+v, %v", k, got, err)
		}
		if k.GPU() != (k.Step == "") {
			t.Errorf("%+v needs a GPU: %t", k, k.GPU())
		}
	}
	for _, stored := range [][2]string{{"remux", "any"}, {"h264.8.sdr", "h264_8"}, {"h264.x.sdr.bt2390", "h264_8"}, {"hevc.10.hdr10.hable.hdr", "dv81"}} {
		if k, err := encode.ParseKey(stored[0], stored[1]); err == nil {
			t.Errorf("ParseKey(%q, %q) = %+v", stored[0], stored[1], k)
		}
	}
}
