package release

import (
	"database/sql/driver"
	"fmt"

	"github.com/jatassi/slipstream/internal/release/internal/upstream"
)

// Source is where a release's video came from.
type Source uint8

const (
	TV Source = iota + 1 // standard definition: SDTV, TVRip
	HDTV
	DVD
	WEBRip
	WEBDL
	Bluray
	Remux
	Cinema // CAM, HDCAM, TS, HDTS, TELESYNC
)

var sourceKeys = [...]string{TV: "tv", HDTV: "hdtv", DVD: "dvd", WEBRip: "webrip", WEBDL: "webdl", Bluray: "bluray", Remux: "remux", Cinema: "cinema"}

func (s Source) String() string { return sourceKeys[s] }

// Quality is one of the 18 fixed qualities. Its value is its place in the
// table, which is only the presets' default order: a Target's tiers rank.
type Quality uint8

const (
	SDTV Quality = iota + 1
	DVDQuality
	WEBRip480p
	HDTV720p
	WEBRip720p
	WEBDL720p
	Bluray720p
	HDTV1080p
	WEBRip1080p
	WEBDL1080p
	Bluray1080p
	Remux1080p
	HDTV2160p
	WEBRip2160p
	WEBDL2160p
	Bluray2160p
	Remux2160p
	CAM
)

// QualityInfo is one row of the quality table.
type QualityInfo struct {
	Key    string // stable on the wire and in the database
	Name   string
	Source Source
	// Resolution is R480p for the SD qualities and zero for CAM, which a
	// resolution never changes.
	Resolution Resolution
	// Floor is the minimum size a new Target starts with, in MiB per
	// minute: TRaSH Guides' movie minimum, 0 where it lists none.
	Floor float64
}

func (i QualityInfo) Cinema() bool { return i.Source == Cinema }

// qualities is the one table, low to high, each with its floor.
var qualities = withFloors([...]QualityInfo{
	SDTV - 1:        {Key: "sdtv", Name: "SDTV", Source: TV, Resolution: R480p},
	DVDQuality - 1:  {Key: "dvd", Name: "DVD", Source: DVD, Resolution: R480p},
	WEBRip480p - 1:  {Key: "webrip-480p", Name: "WEBRip-480p", Source: WEBRip, Resolution: R480p},
	HDTV720p - 1:    {Key: "hdtv-720p", Name: "HDTV-720p", Source: HDTV, Resolution: R720p},
	WEBRip720p - 1:  {Key: "webrip-720p", Name: "WEBRip-720p", Source: WEBRip, Resolution: R720p},
	WEBDL720p - 1:   {Key: "webdl-720p", Name: "WEBDL-720p", Source: WEBDL, Resolution: R720p},
	Bluray720p - 1:  {Key: "bluray-720p", Name: "Bluray-720p", Source: Bluray, Resolution: R720p},
	HDTV1080p - 1:   {Key: "hdtv-1080p", Name: "HDTV-1080p", Source: HDTV, Resolution: R1080p},
	WEBRip1080p - 1: {Key: "webrip-1080p", Name: "WEBRip-1080p", Source: WEBRip, Resolution: R1080p},
	WEBDL1080p - 1:  {Key: "webdl-1080p", Name: "WEBDL-1080p", Source: WEBDL, Resolution: R1080p},
	Bluray1080p - 1: {Key: "bluray-1080p", Name: "Bluray-1080p", Source: Bluray, Resolution: R1080p},
	Remux1080p - 1:  {Key: "remux-1080p", Name: "Remux-1080p", Source: Remux, Resolution: R1080p},
	HDTV2160p - 1:   {Key: "hdtv-2160p", Name: "HDTV-2160p", Source: HDTV, Resolution: R2160p},
	WEBRip2160p - 1: {Key: "webrip-2160p", Name: "WEBRip-2160p", Source: WEBRip, Resolution: R2160p},
	WEBDL2160p - 1:  {Key: "webdl-2160p", Name: "WEBDL-2160p", Source: WEBDL, Resolution: R2160p},
	Bluray2160p - 1: {Key: "bluray-2160p", Name: "Bluray-2160p", Source: Bluray, Resolution: R2160p},
	Remux2160p - 1:  {Key: "remux-2160p", Name: "Remux-2160p", Source: Remux, Resolution: R2160p},
	CAM - 1:         {Key: "cam", Name: "CAM", Source: Cinema},
})

func withFloors(t [CAM]QualityInfo) [CAM]QualityInfo {
	for i := range t {
		t[i].Floor = upstream.TrashFloors[t[i].Name]
	}
	return t
}

// Qualities is every quality in the table's order.
func Qualities() []Quality {
	all := make([]Quality, len(qualities))
	for i := range qualities {
		all[i] = Quality(i + 1)
	}
	return all
}

func (q Quality) Info() QualityInfo { return qualities[q-1] }

func (q Quality) String() string { return q.Info().Key }

func (q Quality) Value() (driver.Value, error) { return q.String(), nil }

func (q Quality) MarshalText() ([]byte, error) { return []byte(q.String()), nil }

func (q *Quality) UnmarshalText(b []byte) error {
	parsed, err := ParseQuality(string(b))
	*q = parsed
	return err
}

func (q *Quality) Scan(v any) error {
	s, ok := v.(string)
	if !ok {
		return fmt.Errorf("scan a quality from %T", v)
	}
	parsed, err := ParseQuality(s)
	*q = parsed
	return err
}

func ParseQuality(key string) (Quality, error) {
	for _, q := range Qualities() {
		if q.Info().Key == key {
			return q, nil
		}
	}
	return 0, fmt.Errorf("%q isn't a quality", key)
}

// QualityOf is the quality of a source at a resolution. A cinema source
// wins over any resolution. 576p, 540p and 360p read as 480p. A missing
// source is the lowest quality at the resolution, and a missing
// resolution the source's lowest. A pair the table lacks is the lowest
// quality at the resolution, so a fact never ranks above what it is.
// Neither known is false.
func QualityOf(s Fact[Source], r Fact[Resolution]) (Quality, bool) {
	source, sourceKnown := s.Get()
	res, resKnown := r.Get()
	if res == R576p || res == R540p || res == R360p {
		res = R480p
	}
	first := func(match func(QualityInfo) bool) (Quality, bool) {
		for _, q := range Qualities() {
			if match(q.Info()) {
				return q, true
			}
		}
		return 0, false
	}
	switch {
	case sourceKnown && source == Cinema:
		return CAM, true
	case sourceKnown && resKnown:
		if q, ok := first(func(i QualityInfo) bool { return i.Source == source && i.Resolution == res }); ok {
			return q, true
		}
		return first(func(i QualityInfo) bool { return i.Resolution == res })
	case resKnown:
		return first(func(i QualityInfo) bool { return i.Resolution == res })
	case sourceKnown:
		return first(func(i QualityInfo) bool { return i.Source == source })
	}
	return 0, false
}
