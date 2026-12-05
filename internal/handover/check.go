package handover

import (
	"context"
	"time"

	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/rpc"
)

// Checks answers Check on the target. The root binds every func.
type Checks struct {
	// Free is the data dir's free bytes.
	Free func(ctx context.Context) (int64, error)
	// Record is this disk's lifecycle op name.
	Record func() (string, error)
	// Certificate is (*certificates.Certificates).CheckFiles.
	Certificate func(ctx context.Context, cert, key, name string) error
	// Mail dials home's mail server from this Node as sending would.
	Mail func(ctx context.Context, host string, port uint16, security string) error
	// Zone is node.zone.
	Zone func() *time.Location
}

// check is what the preview needs from the target. A probe Check carries
// only ChunkSize bytes, so home can time it.
func (s *Service) check(ctx context.Context, req *handoverv1.CheckRequest) (*handoverv1.CheckResponse, error) {
	if req.GetProbeOffset() > 0 {
		return &handoverv1.CheckResponse{Probe: make([]byte, ChunkSize)}, nil
	}
	c := s.cfg.Checks
	free, err := c.Free(ctx)
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "read the data folder's free space: %v", err)
	}
	record, err := c.Record()
	if err != nil {
		return nil, rpc.Errorf(rpc.CodeInternal, "read the lifecycle record: %v", err)
	}
	res := &handoverv1.CheckResponse{
		FreeBytes:   free,
		Record:      record,
		Version:     s.cfg.Version,
		Offsets:     offsetsProto(OffsetsOf(c.Zone(), s.cfg.Clock())),
		Mail:        handoverv1.MailReach_MAIL_REACH_NONE,
		Certificate: handoverv1.CertificateFiles_CERTIFICATE_FILES_NOT_FILES,
	}
	if m := req.GetMail(); m != nil {
		res.Mail = handoverv1.MailReach_MAIL_REACH_REACHED
		if err := c.Mail(ctx, m.GetHost(), uint16(m.GetPort()), m.GetSecurity()); err != nil { //nolint:gosec // G115: home read it as uint16
			s.cfg.Log.Info("this Node can't reach the mail server for the change", "host", m.GetHost(), "error", err)
			res.Mail, res.MailHost, res.MailPort = handoverv1.MailReach_MAIL_REACH_FAILED, m.GetHost(), m.GetPort()
		}
	}
	if p := req.GetCertificate(); p != nil {
		res.Certificate = handoverv1.CertificateFiles_CERTIFICATE_FILES_OK
		if err := c.Certificate(ctx, p.GetCert(), p.GetKey(), p.GetName()); err != nil {
			s.cfg.Log.Info("this Node can't open the certificate files for the change", "cert", p.GetCert(), "error", err)
			res.Certificate = handoverv1.CertificateFiles_CERTIFICATE_FILES_FAILED
		}
	}
	return res, nil
}

// offsetsProto carries the transitions OffsetsOf found, leaving out the
// zero ones.
func offsetsProto(o Offsets) *handoverv1.Offsets {
	p := &handoverv1.Offsets{Now: int32(o.Now)} //nolint:gosec // a UTC offset in seconds fits
	for _, t := range o.Next {
		if !t.At.IsZero() {
			p.Next = append(p.Next, &handoverv1.Transition{AtUnix: t.At.Unix(), Offset: int32(t.Offset)}) //nolint:gosec // as above
		}
	}
	return p
}
