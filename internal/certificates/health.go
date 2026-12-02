package certificates

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/storage"
)

// HealthSource is the certificate's item in the Remote access category,
// with its days left counted at each evaluation.
func (c *Certificates) HealthSource() health.Source {
	return health.Source{Answer: func(ctx context.Context) (health.Answer, error) {
		rec, err := c.load(ctx)
		if err != nil {
			return health.Answer{}, err
		}
		var (
			set   Settings
			every *int64
		)
		err = c.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
			if set, err = settingsIn(ctx, rd); err != nil {
				return err
			}
			every, err = c.cfg.Tasks.EveryIn(ctx, rd, TaskID)
			return err
		})
		if err != nil {
			return health.Answer{}, err
		}
		return healthOf(rec, set, Cadence.Value(every), c.now()), nil
	}}
}

// healthOf is the certificate's item: a failed try with the days left, an
// expired certificate, or files that expire within WarnWithin.
func healthOf(r Record, s Settings, cadence time.Duration, now time.Time) health.Answer {
	if s.Name == "" {
		return health.Answer{}
	}
	sv := r.Served
	if sv != nil && sv.Name != s.Name {
		sv = nil
	}
	item := health.Item{Key: health.KeyOf("certificate"), Level: health.Warn, Says: health.Says{Subject: "Certificate for " + s.Name}}
	var a health.Answer
	if sv != nil && now.Before(sv.NotAfter) {
		a.Next = sv.NotAfter
	}
	rereads := "SlipStream reads the file again every " + every(cadence) + "."
	switch {
	case r.Attempt.Kind == Failed:
		verb := "get"
		if sv != nil {
			verb = "renew"
		}
		because, todo := reason(r.Attempt.Cause, s)
		item.Text = fmt.Sprintf("SlipStream couldn't %s the certificate for %s, because %s. %s", verb, s.Name, because, todo)
		if sv != nil {
			item.Text += " The certificate " + ends(sv.NotAfter, now)
		}
		if !r.Attempt.RetryAt.IsZero() && s.Source != Files {
			item.Detail = []health.Fact{{Label: "Next try", At: r.Attempt.RetryAt}}
		}
		if s.Source != Files {
			item.Action = health.RunAction(string(TaskID))
		}
	case sv == nil:
		return health.Answer{}
	case s.Source == Files && sv.NotAfter.Sub(now) < s.WarnWithin:
		item.Text = fmt.Sprintf("The certificate in %s %s Renew it with the tool that made it. %s", s.CertFile, ends(sv.NotAfter, now), rereads)
	case !now.Before(sv.NotAfter):
		item.Text = fmt.Sprintf("The certificate for %s has expired. SlipStream gets a new one once the name's DNS records name only the Relay Node.", s.Name)
	default:
		if s.Source == Files {
			a.Next = sv.NotAfter.Add(-s.WarnWithin)
		}
		return a
	}
	if sv != nil && !now.Before(sv.NotAfter) {
		item.Level = health.Fail
	}
	a.Items = []health.Item{item}
	return a
}

// ends is the end of a sentence about a certificate: when it expires.
func ends(notAfter, now time.Time) string {
	left := notAfter.Sub(now)
	switch {
	case left <= 0:
		return "has expired."
	case left < day:
		return "expires in less than a day."
	case left < 2*day:
		return "expires in 1 day."
	}
	return "expires in " + strconv.Itoa(int(left/day)) + " days."
}

func every(d time.Duration) string {
	if d == time.Hour {
		return "hour"
	}
	return strconv.Itoa(int(d/time.Hour)) + " hours"
}

// caName is the CA in a sentence.
func caName(s Settings) string {
	if s.Source == OtherCA {
		return s.Directory.Hostname()
	}
	return "Let's Encrypt"
}

// failedWords is a failed try as the Tasks page shows it.
func failedWords(c Cause, s Settings) string {
	because, todo := reason(c, s)
	return fmt.Sprintf("SlipStream couldn't get the certificate for %s, because %s. %s", s.Name, because, todo)
}

// reason is why a try failed, as a clause after "because", and what to do
// as a sentence.
func reason(c Cause, s Settings) (because, todo string) {
	ca := caName(s)
	retries := "SlipStream tries again automatically."
	switch c.Kind {
	case CauseUnreachable:
		return fmt.Sprintf("%s couldn't connect to %s on port %d", ca, c.Host, c.Port),
			fmt.Sprintf("Check that %s is online and that the A record names it.", c.Host)
	case CauseCAA:
		return fmt.Sprintf("a CAA record for %s leaves out %s", s.Name, ca), fmt.Sprintf("Add %s to the CAA record or remove it.", ca)
	case CauseRateLimited:
		return ca + " is limiting requests for this name", retries
	case CauseNoTLSALPN:
		return "this CA doesn't offer the tls-alpn-01 challenge, which SlipStream uses", "Choose another CA or use your own certificate files."
	case CauseDirectory:
		return ca + " isn't responding", retries
	case CauseFiles:
		return filesReason(c, s)
	case CauseRefused:
	}
	return ca + " refused the request", retries
}

func filesReason(c Cause, s Settings) (because, todo string) {
	switch c.Files {
	case Unreadable:
		return "SlipStream can't read " + c.Path, "Check that the file exists and that SlipStream can read it."
	case NotPEM:
		return c.Path + " isn't a PEM file", "Choose the PEM file your certificate tool wrote."
	case KeyMismatch:
		return "the key in " + c.Path + " doesn't match the certificate", "Choose the key that belongs to the certificate."
	case WrongName:
		return "the certificate in " + c.Path + " doesn't cover " + s.Name, "Choose a certificate for " + s.Name + "."
	case EncryptedKey:
		return "the key in " + c.Path + " is encrypted", "Choose an unencrypted PEM key."
	case ExpiredFile:
	}
	return "the certificate in " + c.Path + " has expired", "Renew it with the tool that made it."
}
