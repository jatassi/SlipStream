package engine

import (
	"context"
	"fmt"
	"github.com/jatassi/slipstream/internal/intake"
	"net/mail"
	"strings"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
)

// Mappings is what the Admin decides about a run, and v1's Plex server,
// which isn't secret. A folder mapped to nil leaves its Works behind.
type Mappings struct {
	Folders  map[intake.FolderID]*roots.ID          `json:"folders,omitempty"`
	Profiles map[intake.ProfileID]targets.ProfileID `json:"profiles,omitempty"`
	People   map[intake.PersonID]Choice             `json:"people,omitempty"`
	// Leave is each integration or setting row the Admin leaves behind,
	// by RowKey.String.
	Leave map[string]bool `json:"leave,omitempty"`
	Plex  *PlexServer     `json:"plex,omitempty"`
}

// Choice is a v1 person's email, "" for none, or You: the signed-in
// Admin, for an admin row.
type Choice struct {
	Email string `json:"email,omitempty"`
	You   bool   `json:"you,omitempty"`
}

type PlexServer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Patch changes the mappings it names. A Folders entry of nil leaves the
// folder's Works behind; Leave false brings a row in again.
type Patch struct {
	Folders  map[intake.FolderID]*roots.ID
	Profiles map[intake.ProfileID]targets.ProfileID
	People   map[intake.PersonID]Choice
	Leave    map[string]bool
}

func (m Mappings) with(p Patch) Mappings {
	out := Mappings{Folders: map[intake.FolderID]*roots.ID{}, Profiles: map[intake.ProfileID]targets.ProfileID{}, People: map[intake.PersonID]Choice{}, Leave: map[string]bool{}, Plex: m.Plex}
	for k, v := range m.Folders {
		out.Folders[k] = v
	}
	for k, v := range p.Folders {
		out.Folders[k] = v
	}
	for k, v := range m.Profiles {
		out.Profiles[k] = v
	}
	for k, v := range p.Profiles {
		out.Profiles[k] = v
	}
	for k, v := range m.People {
		out.People[k] = v
	}
	for k, v := range p.People {
		out.People[k] = Choice{Email: strings.TrimSpace(v.Email), You: v.You}
	}
	for k, v := range m.Leave {
		out.Leave[k] = v
	}
	for k, v := range p.Leave {
		if v {
			out.Leave[k] = true
		} else {
			delete(out.Leave, k)
		}
	}
	return out
}

// MappingError is a mapping that names something the run or SlipStream
// doesn't have, or a root or Profile of another type.
type MappingError struct{ What string }

func (e *MappingError) Error() string { return "intake: " + e.What }

// check refuses p's entries that don't fit s and the library.
func (p Patch) check(ctx context.Context, r storage.Reader[file], s Snapshot) error {
	if err := p.checkFolders(ctx, r, s); err != nil {
		return err
	}
	if err := p.checkProfiles(ctx, r, s); err != nil {
		return err
	}
	people := map[intake.PersonID]Person{}
	for _, pe := range s.People {
		people[pe.ID] = pe
	}
	for id, c := range p.People {
		pe, ok := people[id]
		switch {
		case !ok:
			return &MappingError{fmt.Sprintf("SlipStream v1 has no user %d", id)}
		case c.You && !pe.Admin:
			return &MappingError{pe.Username + " isn't an admin in SlipStream v1, so isn't you"}
		}
	}
	return nil
}

func (p Patch) checkFolders(ctx context.Context, r storage.Reader[file], s Snapshot) error {
	folders := map[intake.FolderID]Folder{}
	for _, f := range s.Folders {
		folders[f.ID] = f
	}
	all, err := rootsIn(ctx, r)
	if err != nil {
		return err
	}
	for id, to := range p.Folders {
		f, ok := folders[id]
		if !ok {
			return &MappingError{fmt.Sprintf("SlipStream v1 has no library folder %d", id)}
		}
		if to == nil {
			continue
		}
		root, ok := all[*to]
		if !ok {
			return &MappingError{"There's no library root " + to.String()}
		}
		if root.ContentType != f.Type {
			return &MappingError{f.Path + " can't go to a library root that isn't one of its kind"}
		}
	}
	return nil
}

func (p Patch) checkProfiles(ctx context.Context, r storage.Reader[file], s Snapshot) error {
	profiles, err := targets.AllProfiles(ctx, r)
	if err != nil {
		return err
	}
	byID := map[targets.ProfileID]targets.Profile{}
	for _, pr := range profiles {
		byID[pr.ID] = pr
	}
	known := map[intake.ProfileID]Profile{}
	for _, pr := range s.Profiles {
		known[pr.ID] = pr
	}
	for id, to := range p.Profiles {
		pr, ok := known[id]
		if !ok {
			return &MappingError{fmt.Sprintf("SlipStream v1 has no quality profile %d", id)}
		}
		if byID[to].ContentType != pr.Type {
			return &MappingError{pr.Name + " can't become a Profile that isn't one of its kind"}
		}
	}
	return nil
}

type EmailProblem string

const (
	EmailTaken    EmailProblem = "email_taken"
	EmailRepeated EmailProblem = "email_repeated"
	EmailInvalid  EmailProblem = "email_invalid"
)

// EmailError is the first person whose email can't be theirs.
type EmailError struct {
	Person   intake.PersonID
	Username string
	Email    string
	Problem  EmailProblem
}

func (e *EmailError) Error() string {
	return fmt.Sprintf("intake: %s's email %s: %s", e.Username, e.Email, e.Problem)
}

// checkPeople refuses a mapping with more than one You, or an email that
// isn't an address, that two people share, or that an Account other
// than you already has. An empty email is allowed.
func checkPeople(ctx context.Context, r storage.Reader[file], s Snapshot, m Mappings, you identity.AccountID) error {
	seen := map[string]intake.PersonID{}
	yous := 0
	for _, pe := range s.People {
		c := m.People[pe.ID]
		if c.You {
			yous++
			if yous > 1 || you.IsZero() {
				return &MappingError{pe.Username + " can't be you too"}
			}
			continue
		}
		if c.Email == "" {
			continue
		}
		email := strings.ToLower(c.Email)
		fail := func(p EmailProblem) error {
			return &EmailError{Person: pe.ID, Username: pe.Username, Email: c.Email, Problem: p}
		}
		if !isAddress(c.Email) {
			return fail(EmailInvalid)
		}
		if _, ok := seen[email]; ok {
			return fail(EmailRepeated)
		}
		seen[email] = pe.ID
		if _, ok, err := identity.EmailHolder(ctx, r, email); err != nil {
			return err
		} else if ok {
			return fail(EmailTaken)
		}
	}
	return nil
}

// isAddress is whether s is a bare email address.
func isAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && a.Name == ""
}
