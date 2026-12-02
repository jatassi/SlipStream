// Package certificatesapi is the certificate the Relay Node's TLS end
// serves for the UI and portal, S52 (Relay Node): its name, where it comes
// from, the CA's terms and its settings panel. Every operation translates
// HTTP; certificates decides.
package certificatesapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/api"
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

func Routes(r *api.Router) {
	o := r.Owner("certificates", api.Admin)

	api.Register(o, api.Admin, api.Op{
		ID: "getCertificate", Method: http.MethodGet, Path: "/certificates",
		Summary: "Get the certificate for the UI and portal through the Relay Node: its name, source and stage",
		Status:  http.StatusOK, Errors: []*api.Code{notBuiltYet},
	}, getCertificate)
	api.Register(o, api.Admin, api.Op{
		ID: "setCertificateName", Method: http.MethodPut, Path: "/certificates/name",
		Summary: "Set the domain name the certificate covers",
		Status:  http.StatusOK, Errors: []*api.Code{nameNotDNS, notBuiltYet},
	}, setCertificateName)
	api.Register(o, api.Admin, api.Op{
		ID: "setCertificateSource", Method: http.MethodPut, Path: "/certificates/source",
		Summary: "Choose where the certificate comes from: Let's Encrypt, another CA or files",
		Status:  http.StatusOK, Errors: []*api.Code{directoryNotHTTPS, eabIncomplete, notBuiltYet},
	}, setCertificateSource)
	api.Register(o, api.Admin, api.Op{
		ID: "setCertificateFiles", Method: http.MethodPut, Path: "/certificates/files",
		Summary: "Use a certificate and key from files on the Controller, checked as they are saved",
		Status:  http.StatusOK, Errors: []*api.Code{filesRefused.Code, notBuiltYet},
	}, setCertificateFiles)
	api.Register(o, api.Admin, api.Op{
		ID: "acceptCertificateTerms", Method: http.MethodPost, Path: "/certificates/terms",
		Summary: "Accept the CA's terms of service and get the certificate",
		Status:  http.StatusOK, Errors: []*api.Code{notBuiltYet},
	}, acceptCertificateTerms)
	api.Register(o, api.Admin, api.Op{
		ID: "getCertificateSettings", Method: http.MethodGet, Path: "/certificates/settings",
		Summary: "Get the certificate's settings",
		Status:  http.StatusOK, Errors: []*api.Code{notBuiltYet},
	}, getCertificateSettings)
	api.Register(o, api.Admin, api.Op{
		ID: "patchCertificateSettings", Method: http.MethodPatch, Path: "/certificates/settings",
		Summary: "Change the certificate's settings by key, all or none",
		Status:  http.StatusOK, Errors: []*api.Code{settingapi.ErrOutOfRange, settingapi.ErrUnknown, notBuiltYet},
	}, patchCertificateSettings)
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
	URL      string `json:"url"`
	Accepted bool   `json:"accepted" doc:"The Admin accepted these terms"`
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
