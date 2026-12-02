// Package certificatesapi is the certificate the Relay Node's TLS end
// serves for the UI and portal, S52 (Relay Node): its name, where it comes
// from, the CA's terms and its settings panel. Every operation translates
// HTTP; certificates decides.
package certificatesapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/settingapi"
)

var (
	nameNotDNS        = api.NewCode(http.StatusUnprocessableEntity, "certificate_name", "Enter a domain name, such as slipstream.example.com")
	directoryNotHTTPS = api.NewCode(http.StatusUnprocessableEntity, "directory_not_https", "Enter the CA's ACME directory as an https:// address")
	eabIncomplete     = api.NewCode(http.StatusUnprocessableEntity, "eab_incomplete", "Enter both the key ID and the key your CA gave you")
	filesRefused      = api.NewCarryingMembers[filesFact](http.StatusUnprocessableEntity, "certificate_files", "SlipStream can't use these certificate files")
)

// filesFact is the first check the certificate files failed.
type filesFact struct {
	Fact   string   `json:"fact" enum:"unreadable,not-pem,key-mismatch,wrong-name,expired,encrypted-key"`
	Path   string   `json:"path" doc:"The file the check failed on"`
	Covers []string `json:"covers" nullable:"false" doc:"The names the certificate covers, for wrong-name"`
}

// Owner is the Node's certificate for the UI and portal.
type Owner interface {
	// Certificates is false unless the Node is a Controller.
	Certificates() (*certificates.Certificates, bool)
}

func Routes(r *api.Router, n Owner) {
	o := r.Owner("certificates", api.Admin)
	h := handlers{n}

	api.Register(o, api.Admin, api.Op{
		ID: "getCertificate", Method: http.MethodGet, Path: "/certificates",
		Summary: "Get the certificate for the UI and portal through the Relay Node: its name, source and stage",
		Status:  http.StatusOK,
	}, h.getCertificate)
	api.Register(o, api.Admin, api.Op{
		ID: "setCertificateName", Method: http.MethodPut, Path: "/certificates/name",
		Summary: "Set the domain name the certificate covers",
		Status:  http.StatusOK, Errors: []*api.Code{nameNotDNS},
	}, h.setCertificateName)
	api.Register(o, api.Admin, api.Op{
		ID: "setCertificateSource", Method: http.MethodPut, Path: "/certificates/source",
		Summary: "Choose where the certificate comes from: lets-encrypt, other-ca or files",
		Status:  http.StatusOK, Errors: []*api.Code{directoryNotHTTPS, eabIncomplete},
	}, h.setCertificateSource)
	api.Register(o, api.Admin, api.Op{
		ID: "setCertificateFiles", Method: http.MethodPut, Path: "/certificates/files",
		Summary: "Use a certificate and key from files on the Controller, checked as they are saved",
		Status:  http.StatusOK, Errors: []*api.Code{filesRefused.Code},
	}, h.setCertificateFiles)
	api.Register(o, api.Admin, api.Op{
		ID: "acceptCertificateTerms", Method: http.MethodPost, Path: "/certificates/terms",
		Summary: "Accept the CA's terms of service and get the certificate",
		Status:  http.StatusOK,
	}, h.acceptCertificateTerms)
	api.Register(o, api.Admin, api.Op{
		ID: "getCertificateSettings", Method: http.MethodGet, Path: "/certificates/settings",
		Summary: "Get the certificate's settings",
		Status:  http.StatusOK,
	}, h.getCertificateSettings)
	api.Register(o, api.Admin, api.Op{
		ID: "patchCertificateSettings", Method: http.MethodPatch, Path: "/certificates/settings",
		Summary: "Change the certificate's settings by key, all or none",
		Status:  http.StatusOK, Errors: []*api.Code{settingapi.ErrOutOfRange, settingapi.ErrUnknown},
	}, h.patchCertificateSettings)
}

type certificateOutput struct{ Body certificate }

type certificate struct {
	Name      string     `json:"name" doc:"The domain name the certificate covers; empty until it is set"`
	Source    string     `json:"source" enum:"lets-encrypt,other-ca,files"`
	Directory string     `json:"directory,omitempty" doc:"The CA's ACME directory; absent unless the source is other-ca"`
	EABKeyID  string     `json:"eabKeyId,omitempty" doc:"The External Account Binding key ID; absent unless the CA needs one"`
	CertFile  string     `json:"certFile,omitempty" doc:"Absent unless the source is files"`
	KeyFile   string     `json:"keyFile,omitempty" doc:"Absent unless the source is files"`
	Stage     string     `json:"stage" enum:"none,pending-terms,waiting-for-name,ordering,valid,renewing,failed,expired"`
	NotAfter  *time.Time `json:"notAfter,omitempty" doc:"When the served certificate expires; absent before one is served"`
	DaysLeft  *int       `json:"daysLeft,omitempty" doc:"Whole days until notAfter; absent before a certificate is served"`
	Cause     string     `json:"cause,omitempty" doc:"Why the last try failed and what to do; absent unless the stage is failed"`
	RetryAt   *time.Time `json:"retryAt,omitempty" doc:"When SlipStream tries again; absent unless a failed try waits"`
	Terms     *terms     `json:"terms,omitempty" doc:"The CA's terms of service; absent for files"`
}

type terms struct {
	Directory string `json:"directory" doc:"The ACME directory whose terms these are"`
	URL       string `json:"url"`
	Accepted  bool   `json:"accepted" doc:"The Admin accepted these terms"`
}

type nameInput struct {
	Body struct {
		Name string `json:"name" maxLength:"253" doc:"A domain name, such as slipstream.example.com"`
	}
}

type sourceInput struct {
	Body struct {
		Source    string `json:"source" enum:"lets-encrypt,other-ca,files"`
		Directory string `json:"directory,omitempty" doc:"The CA's ACME directory, for other-ca"`
		EABKeyID  string `json:"eabKeyId,omitempty" doc:"The External Account Binding key ID, for a CA that needs one"`
		EABKey    string `json:"eabKey,omitempty" doc:"The External Account Binding HMAC key, base64url, sent with eabKeyId"`
	}
}

type filesInput struct {
	Body struct {
		CertFile string `json:"certFile" doc:"The absolute path of the certificate chain, PEM"`
		KeyFile  string `json:"keyFile" doc:"The absolute path of its private key, PEM"`
	}
}

type termsInput struct {
	Body struct {
		Directory string `json:"directory" doc:"The ACME directory whose terms these are"`
		URL       string `json:"url" doc:"The terms' URL as the directory lists it"`
	}
}

type settings struct {
	Settings []api.OneOf[settingapi.Field] `json:"settings" nullable:"false" doc:"Renew share, and for files how early Health warns before they expire"`
}

type settingsOutput struct{ Body settings }

type settingsInput struct {
	Body struct {
		Values map[string]json.RawMessage `json:"values" doc:"Each setting's new value by key, all or none; null resets one to its default"`
	}
}

type handlers struct{ n Owner }

func (h handlers) open() *certificates.Certificates {
	c, ok := h.n.Certificates()
	if !ok {
		panic("certificatesapi: an Admin operation ran on a Node that is no Controller")
	}
	return c
}

func (h handlers) getCertificate(ctx context.Context, _ identity.Admin, _ *struct{}) (*certificateOutput, error) {
	return h.view(ctx)
}

func (h handlers) setCertificateName(ctx context.Context, a identity.Admin, in *nameInput) (*certificateOutput, error) {
	if err := h.open().SetName(ctx, a, in.Body.Name); err != nil {
		return nil, refused(err)
	}
	return h.view(ctx)
}

func (h handlers) setCertificateSource(ctx context.Context, a identity.Admin, in *sourceInput) (*certificateOutput, error) {
	src := certificates.SourceInput{Directory: in.Body.Directory, EABKeyID: in.Body.EABKeyID}
	switch in.Body.Source {
	case "lets-encrypt":
		src.Source = certificates.LetsEncrypt
	case "other-ca":
		src.Source = certificates.OtherCA
	case "files":
		return nil, api.Invalid.On("source", "Save the certificate and key paths to use your own files.")
	}
	key, err := base64.RawURLEncoding.DecodeString(in.Body.EABKey)
	if err != nil {
		return nil, api.Invalid.On("eabKey", "Enter the key exactly as your CA gave it, in base64url.")
	}
	src.EABKey = key
	if err := h.open().SetSource(ctx, a, src); err != nil {
		return nil, refused(err)
	}
	return h.view(ctx)
}

func (h handlers) setCertificateFiles(ctx context.Context, a identity.Admin, in *filesInput) (*certificateOutput, error) {
	src := certificates.SourceInput{Source: certificates.Files, CertFile: in.Body.CertFile, KeyFile: in.Body.KeyFile}
	if err := h.open().SetSource(ctx, a, src); err != nil {
		return nil, refused(err)
	}
	return h.view(ctx)
}

func (h handlers) acceptCertificateTerms(ctx context.Context, a identity.Admin, in *termsInput) (*certificateOutput, error) {
	if err := h.open().AcceptTerms(ctx, a, certificates.Terms{Directory: in.Body.Directory, URL: in.Body.URL}); err != nil {
		return nil, err
	}
	return h.view(ctx)
}

func (h handlers) getCertificateSettings(ctx context.Context, _ identity.Admin, _ *struct{}) (*settingsOutput, error) {
	return h.settings(ctx)
}

func (h handlers) patchCertificateSettings(ctx context.Context, _ identity.Admin, in *settingsInput) (*settingsOutput, error) {
	if err := h.open().Panel().Apply(ctx, setting.Patch(in.Body.Values)); err != nil {
		return nil, settingapi.Refused(err)
	}
	return h.settings(ctx)
}

func (h handlers) settings(ctx context.Context) (*settingsOutput, error) {
	fields, err := h.open().Panel().Fields(ctx)
	if err != nil {
		return nil, err
	}
	return &settingsOutput{Body: settings{Settings: settingapi.FieldsOf(fields)}}, nil
}

func refused(err error) error {
	if fe, ok := errors.AsType[*certificates.FilesError](err); ok {
		return filesRefused.With(filesFact{Fact: fe.Kind.Word(), Path: fe.Path, Covers: append([]string{}, fe.Covers...)})
	}
	switch {
	case errors.Is(err, certificates.ErrNameNotDNS):
		return nameNotDNS
	case errors.Is(err, certificates.ErrDirectoryNotHTTPS):
		return directoryNotHTTPS
	case errors.Is(err, certificates.ErrEABIncomplete):
		return eabIncomplete
	case errors.Is(err, certificates.ErrPathNotAbsolute):
		return api.Invalid.Because("Enter the certificate and key as absolute paths, such as /etc/ssl/slipstream.pem.")
	}
	return err
}

var stageWords = map[certificates.Stage]string{
	certificates.None: "none", certificates.PendingTerms: "pending-terms", certificates.WaitingForName: "waiting-for-name",
	certificates.Ordering: "ordering", certificates.Valid: "valid", certificates.Renewing: "renewing",
	certificates.FailedStage: "failed", certificates.Expired: "expired",
}

func (h handlers) view(ctx context.Context) (*certificateOutput, error) {
	v, err := h.open().View(ctx)
	if err != nil {
		return nil, err
	}
	s := v.Settings
	out := certificate{
		Name: s.Name, Source: string(s.Source.Word()), CertFile: s.CertFile, KeyFile: s.KeyFile,
		Stage: stageWords[v.Stage], Cause: v.Failed,
	}
	if s.Directory != nil {
		out.Directory = s.Directory.String()
	}
	if s.EAB != nil {
		out.EABKeyID = s.EAB.KeyID
	}
	if !v.NotAfter.IsZero() {
		days := max(0, int(time.Until(v.NotAfter)/(24*time.Hour)))
		out.NotAfter, out.DaysLeft = &v.NotAfter, &days
	}
	if !v.RetryAt.IsZero() {
		out.RetryAt = &v.RetryAt
	}
	if v.Terms != nil {
		out.Terms = &terms{Directory: v.Terms.Directory, URL: v.Terms.URL, Accepted: v.TermsAccepted}
	}
	return &certificateOutput{Body: out}, nil
}
