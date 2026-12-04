package certificates

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/certificates/internal/library"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

// Source is where the certificate comes from.
type Source uint8

const (
	LetsEncrypt Source = iota + 1
	OtherCA
	Files
)

// SourceWord is a Source as certificates.source stores it.
type SourceWord string

var sourceWords = map[SourceWord]Source{"lets-encrypt": LetsEncrypt, "other-ca": OtherCA, "files": Files}

func (s Source) Word() SourceWord {
	for w, src := range sourceWords {
		if src == s {
			return w
		}
	}
	panic("certificates: a source without a word")
}

// The Certificate heading of Settings › Access › Remote access.
var (
	SourceChoice = setting.Choice[SourceWord]{
		Key: "certificates.source", Label: "Where the certificate comes from", Default: "lets-encrypt",
		Options: []setting.Option[SourceWord]{
			{Value: "lets-encrypt", Label: "Let's Encrypt"},
			{Value: "other-ca", Label: "Another ACME CA"},
			{Value: "files", Label: "My own certificate files"},
		},
	}
	RenewShare = setting.Count{
		Key: "certificates.renewShare", Label: "Renew when less than this much of its lifetime is left",
		Default: 33, Min: 10, Max: 50, Unit: setting.Noun{One: "%", Many: "%"},
	}
	WarnWithin = setting.Duration{
		Key: "certificates.warnWithin", Label: "Warn when my certificate expires within",
		Default: 14 * day, Min: day, Max: 60 * day, Step: day,
	}
	Cadence = setting.Duration{
		Key: "tasks." + string(TaskID) + ".cadence", Label: "Check the certificate every",
		Default: 12 * time.Hour, Min: time.Hour, Max: 12 * time.Hour, Step: time.Hour,
		Floor: "ACME renewal windows call for a check at least twice a day.",
	}
)

const day = 24 * time.Hour

type Settings struct {
	// Name is the DNS name the certificate covers, empty until the DNS step.
	Name   string
	Source Source
	// Directory is the ACME directory of OtherCA.
	Directory *url.URL
	// EAB is OtherCA's External Account Binding, nil when it needs none.
	EAB *EAB
	// CertFile and KeyFile are the Files source's absolute paths.
	CertFile string
	KeyFile  string
	// RenewShare is the percent of the lifetime left that starts a renewal.
	RenewShare int
	// WarnWithin is how long before a file certificate expires Health warns.
	WarnWithin time.Duration
	// Terms are the last terms the Admin accepted, nil before any.
	Terms *Terms
}

type EAB struct {
	KeyID string
	// Key is the HMAC key.
	Key secret.Sealed
}

type Terms struct {
	Directory string
	URL       string
}

var eabColumn = secret.NewColumn("certificates_settings.eab_key_sealed")

// SourceID is a digest of what makes a certificate: the source, its
// directory or file paths, and the name.
type SourceID [32]byte

func (s Settings) ID() SourceID {
	parts := []string{string(s.Source.Word()), s.Name, s.CertFile, s.KeyFile}
	if s.Directory != nil {
		parts = append(parts, s.Directory.String())
	}
	return sha256.Sum256([]byte(strings.Join(parts, "\x00")))
}

func (s Settings) accepted(d Directory) bool {
	return s.Terms != nil && *s.Terms == Terms{Directory: d.URL, URL: d.Terms}
}

func settingsOf(row library.Row) Settings {
	s := Settings{
		Name:       deref(row.Name),
		Source:     sourceWords[SourceWord(row.Source)],
		CertFile:   deref(row.CertFile),
		KeyFile:    deref(row.KeyFile),
		RenewShare: int(RenewShare.Value(row.RenewShare)),
		WarnWithin: WarnWithin.Value(row.WarnWithinSeconds),
	}
	if row.Directory != nil {
		s.Directory, _ = url.Parse(*row.Directory)
	}
	if row.EabKeyID != nil {
		s.EAB = &EAB{KeyID: *row.EabKeyID, Key: *row.EabKeySealed}
	}
	if row.TermsUrl != nil {
		s.Terms = &Terms{Directory: *row.TermsDirectory, URL: *row.TermsUrl}
	}
	return s
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func settingsIn(ctx context.Context, rd storage.Reader[storage.Library]) (Settings, error) {
	row, err := library.New(rd).GetSettings(ctx)
	return settingsOf(row), err
}

func (c *Certificates) settings(ctx context.Context) (s Settings, err error) {
	err = c.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		s, err = settingsIn(ctx, rd)
		return err
	})
	return s, err
}

// NameIn is the certificate's name in rd, empty while none is set.
func NameIn(ctx context.Context, rd storage.Reader[storage.Library]) (string, error) {
	s, err := settingsIn(ctx, rd)
	return s.Name, err
}

var (
	ErrNameNotDNS        = errors.New("the name isn't a domain name")
	ErrDirectoryNotHTTPS = errors.New("the ACME directory isn't an https URL")
	ErrEABIncomplete     = errors.New("the External Account Binding needs both a key ID and a key")
	ErrPathNotAbsolute   = errors.New("the certificate files need absolute paths")
)

// SetName stores the name the certificate covers and runs the task, which
// reads the CA's terms for the dialog.
func (c *Certificates) SetName(ctx context.Context, a identity.Admin, name string) error {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	if !isDNSName(name) {
		return ErrNameNotDNS
	}
	return c.changeSettings(ctx, a, func(ctx context.Context, q *library.Queries) error {
		return q.SetName(ctx, &name)
	})
}

func isDNSName(name string) bool {
	if name == "" || len(name) > 253 || net.ParseIP(name) != nil || !strings.Contains(name, ".") {
		return false
	}
	for label := range strings.SplitSeq(name, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

// SourceInput is a new source with what it needs: the directory and an
// optional EAB pair for OtherCA, the two paths for Files.
type SourceInput struct {
	Source    Source
	Directory string
	EABKeyID  string
	// EABKey is the HMAC key, decoded.
	EABKey   []byte
	CertFile string
	KeyFile  string
}

// SetSource stores where the certificate comes from. Files are checked as
// they are saved, against the stored name.
func (c *Certificates) SetSource(ctx context.Context, a identity.Admin, in SourceInput) error {
	p := library.SourceParams{Source: string(in.Source.Word())}
	switch in.Source {
	case LetsEncrypt:
	case OtherCA:
		u, err := url.Parse(in.Directory)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return ErrDirectoryNotHTTPS
		}
		dir := u.String()
		p.Directory = &dir
		if (in.EABKeyID == "") != (len(in.EABKey) == 0) {
			return ErrEABIncomplete
		}
		if in.EABKeyID != "" {
			sealed := c.cfg.Sealer.Seal(in.EABKey, eabColumn.Single())
			p.EabKeyID, p.EabKeySealed = &in.EABKeyID, &sealed
		}
	case Files:
		if !filepath.IsAbs(in.CertFile) || !filepath.IsAbs(in.KeyFile) {
			return ErrPathNotAbsolute
		}
		s, err := c.settings(ctx)
		if err != nil {
			return err
		}
		if _, err := CheckFiles(in.CertFile, in.KeyFile, s.Name, c.now()); err != nil {
			return err
		}
		p.CertFile, p.KeyFile = &in.CertFile, &in.KeyFile
	}
	return c.changeSettings(ctx, a, func(ctx context.Context, q *library.Queries) error {
		return q.SetSource(ctx, p)
	})
}

// AcceptTerms stores the terms the Admin accepted, which survive a
// restore, and runs the task to get the certificate.
func (c *Certificates) AcceptTerms(ctx context.Context, a identity.Admin, t Terms) error {
	return c.changeSettings(ctx, a, func(ctx context.Context, q *library.Queries) error {
		return q.SetTerms(ctx, library.TermsParams{TermsDirectory: &t.Directory, TermsUrl: &t.URL})
	})
}

// changeSettings stores one change, ends a failure that waited for it and
// runs the task now, or again once the run under way ends.
func (c *Certificates) changeSettings(ctx context.Context, a identity.Admin, write func(context.Context, *library.Queries) error) error {
	if err := c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return write(ctx, library.New(tx))
	}); err != nil {
		return err
	}
	if err := c.commit(ctx, SettingsChanged{}); err != nil {
		return err
	}
	var by storage.UUID
	if acc, ok := a.Account(); ok {
		by = acc.Profile().ID.UUID
	}
	_, err := c.cfg.Tasks.Start(ctx, tasks.Start{Task: TaskID, Trigger: tasks.ByRunNow, By: by, Units: []tasks.UnitKey{unitKey}})
	if errors.Is(err, tasks.ErrUnknownTask) {
		return nil
	}
	return err
}

// Panel is the Certificate heading's settings: the cadence, which tasks
// stores, the renew share and the files' warning.
func (c *Certificates) Panel() setting.Panel { return panel{c} }

type panel struct{ c *Certificates }

func (p panel) Fields(ctx context.Context) ([]setting.Field, error) {
	var (
		row   library.Row
		every *int64
	)
	err := p.c.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		if row, err = library.New(rd).GetSettings(ctx); err != nil {
			return err
		}
		every, err = p.c.cfg.Tasks.EveryIn(ctx, rd, TaskID)
		return err
	})
	if err != nil {
		return nil, err
	}
	fields := []setting.Field{Cadence.Field(every), RenewShare.Field(row.RenewShare)}
	if sourceWords[SourceWord(row.Source)] == Files {
		fields = append(fields, WarnWithin.Field(row.WarnWithinSeconds))
	}
	return fields, nil
}

// Apply stores the patch, all or none: the renew share and the warning in
// one Write, then the cadence through tasks.
func (p panel) Apply(ctx context.Context, patch setting.Patch) error {
	var cadence *setting.Stored[int64]
	err := p.c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := library.New(tx)
		row, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		next := library.TuningParams{RenewShare: row.RenewShare, WarnWithinSeconds: row.WarnWithinSeconds}
		for _, key := range slices.Sorted(maps.Keys(patch)) {
			if err := parseInto(key, patch[key], &next, &cadence); err != nil {
				return err
			}
		}
		return q.SetTuning(ctx, next)
	})
	if err != nil {
		return err
	}
	if cadence != nil {
		if err := p.c.cfg.Tasks.SetCadence(ctx, TaskID, *cadence); err != nil {
			return err
		}
	}
	p.c.cfg.Changed.Publish(ctx, Changed{})
	return nil
}

func parseInto(key string, raw json.RawMessage, next *library.TuningParams, cadence **setting.Stored[int64]) error {
	switch key {
	case RenewShare.Key:
		v, err := RenewShare.ParseJSON(raw)
		next.RenewShare = v.Override()
		return err
	case WarnWithin.Key:
		v, err := WarnWithin.ParseJSON(raw)
		next.WarnWithinSeconds = v.Override()
		return err
	case Cadence.Key:
		v, err := Cadence.ParseJSON(raw)
		*cadence = &v
		return err
	}
	return &setting.UnknownKeyError{Key: key}
}
