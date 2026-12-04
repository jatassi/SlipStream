package scenario

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// MemberRequests is a Member's request settings, which the Member's Signup
// link grants.
type MemberRequests struct {
	AutoApprove bool `yaml:"auto_approve,omitempty"`
	// Limits are the Requests a week approved automatically, by Content
	// Type: null for No limit. A type left out uses the default.
	Limits map[string]*int `yaml:"limits,omitempty"`
}

// Request is a Request a Member makes once the library is seeded, as the
// Member's own client would: the Work by its catalog key, and its levels
// and Items by the keys the requestable record names.
type Request struct {
	By          string   `jsonschema:"required"                            yaml:"by"`
	ContentType string   `jsonschema:"required,enum=movie,enum=series"     yaml:"content_type"`
	Key         string   `jsonschema:"required,pattern=^[0-9]+$"          yaml:"key"`
	Levels      []string `jsonschema:"uniqueItems=true"                    yaml:"levels,omitempty"`
	Items       []string `jsonschema:"uniqueItems=true"                    yaml:"items,omitempty"`
	Future      bool     `yaml:"future,omitempty"`
	Note        string   `jsonschema:"maxLength=200"                       yaml:"note,omitempty"`
	// Followers are the Members who follow the Request once it is made.
	Followers []string `jsonschema:"uniqueItems=true" yaml:"followers,omitempty"`
}

// RequestSettings are the Admin's Requests settings the world saves before
// the Requests are made.
type RequestSettings struct {
	// ReadyWait is requests.readyWait, in whole minutes.
	ReadyWait time.Duration `jsonschema:"required" yaml:"ready_wait"`
}

const longestReadyWait = 24 * time.Hour

const maxWeekly = 100

func (s Scenario) checkMemberRequests(add func(format string, args ...any), m Member) {
	if m.Requests == nil {
		return
	}
	for _, t := range slices.Sorted(maps.Keys(m.Requests.Limits)) {
		if !s.hasRoot(t) {
			add("member %s has a request limit for %s, which no library root holds", m.Email, t)
		}
		if w := m.Requests.Limits[t]; w != nil && (*w < 0 || *w > maxWeekly) {
			add("member %s request limit for %s is %d; a limit is 0 to %d", m.Email, t, *w, maxWeekly)
		}
	}
}

func (s Scenario) checkRequests(add func(format string, args ...any)) {
	if len(s.Requests) > 0 && s.Library == nil {
		add("requests are set, and no library holds their Works")
		return
	}
	for i, r := range s.Requests {
		what := "request " + strconv.Itoa(i+1)
		if !slices.ContainsFunc(s.Members, func(m Member) bool { return strings.EqualFold(m.Email, r.By) }) {
			add("%s is by %s, who isn't a member", what, r.By)
		}
		if !s.hasRoot(r.ContentType) {
			add("%s asks for a %s, which no library root holds", what, r.ContentType)
		}
		if !s.catalogHas(r.ContentType, r.Key) {
			add("%s asks for %s %s, which the catalog doesn't list", what, r.ContentType, r.Key)
		}
		for j, f := range r.Followers {
			switch {
			case strings.EqualFold(f, r.By):
				add("%s is followed by %s, who made it", what, f)
			case !slices.ContainsFunc(s.Members, func(m Member) bool { return strings.EqualFold(m.Email, f) }):
				add("%s is followed by %s, who isn't a member", what, f)
			case slices.ContainsFunc(r.Followers[:j], func(o string) bool { return strings.EqualFold(o, f) }):
				add("%s lists follower %s twice", what, f)
			}
		}
	}
	if rs := s.RequestSettings; rs != nil {
		if s.Library == nil {
			add("request_settings is set, and no library seeds the Requests")
		}
		if rs.ReadyWait < 0 || rs.ReadyWait > longestReadyWait || rs.ReadyWait%time.Minute != 0 {
			add("request_settings ready_wait is %s; it is whole minutes from 0 to %s", rs.ReadyWait, longestReadyWait)
		}
	}
}

// catalogHas reports whether the fakes serve the Work of type t whose key
// is key: a TMDB movie id or a TVDB series id.
func (s Scenario) catalogHas(t, key string) bool {
	id, err := strconv.ParseInt(key, 10, 64)
	if err != nil {
		return false
	}
	switch t {
	case "movie":
		if s.TMDB == nil {
			return false
		}
		_, ok := s.TMDB.Movie(id)
		return ok
	case "series":
		if s.TVDB == nil {
			return false
		}
		_, ok := s.TVDB.Find(id)
		return ok
	}
	return false
}

func (s Scenario) hasRoot(t string) bool {
	return s.Library != nil && slices.ContainsFunc(s.Library.Roots, func(r LibraryRoot) bool { return r.ContentType == t })
}
