package pairing_test

import (
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

var (
	homeKey  = link.NewPrivateKey([32]byte{1}).Public()
	oldKey   = link.NewPrivateKey([32]byte{2}).Public()
	edgeKey  = link.NewPrivateKey([32]byte{3}).Public()
	laterKey = link.NewPrivateKey([32]byte{4}).Public()
)

func addresses(t *testing.T, in ...string) link.Addresses {
	t.Helper()
	var list []netip.AddrPort
	for _, a := range in {
		list = append(list, netip.MustParseAddrPort(a))
	}
	a, err := link.ParseAddresses(list)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func nodeID(t *testing.T, s string) role.NodeID {
	t.Helper()
	id, err := storage.ParseUUID(s)
	if err != nil {
		t.Fatal(err)
	}
	return role.NodeID{UUID: id}
}

// recordBody is a pairing.json of schema naming home, with sup as its one
// superseded entry's extra fields (none when "-") and extra as the
// record's.
func recordBody(schema int, sup, extra string) string {
	superseded := `{"key":"` + oldKey.String() + `","byKey":"` + homeKey.String() + `","at":"2026-01-02T03:04:05Z"` + sup + `}`
	if sup == "-" {
		superseded = ""
	}
	return `{"schema":` + strconv.Itoa(schema) + `,"nodeId":"0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f90",` +
		`"controller":{"key":"` + homeKey.String() + `","name":"home","addresses":["127.0.0.2:8485"]},` +
		`"superseded":[` + superseded + `],"pairedAt":"2026-01-02T03:04:05Z"` + extra + `}`
}

// TestRecordSchemas reads a record of each schema as it was and writes it
// back at the lowest schema that holds its fields, so a cluster that never
// changed Controller keeps writing schema 3. A record of another schema,
// or with a field its schema lacks, is refused.
func TestRecordSchemas(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	base := pairing.Record{
		NodeID:         nodeID(t, "0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f90"),
		Controller:     link.Target{Key: homeKey, Addresses: addresses(t, "127.0.0.2:8485"), Spliceable: true},
		ControllerName: "home",
		PairedAt:       at,
	}
	with := func(f func(*pairing.Record)) pairing.Record {
		r := base
		r.Superseded = []pairing.Superseded{{Key: oldKey, By: homeKey, At: at}}
		f(&r)
		return r
	}
	plain := with(func(*pairing.Record) {})
	notice := link.Redirect{Notice: []byte{1, 2, 3}, Signature: []byte{4, 5, 6}}
	redirecting := `,"generation":1,"redirecting":{"handoverId":"ab12","notice":"AQID","signature":"BAUG","entries":[` +
		`{"nodeId":"0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f91","key":"` + edgeKey.String() + `","dial":["203.0.113.7:8485"]},` +
		`{"nodeId":"0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f92","key":"` + laterKey.String() + `"}]}`
	for _, c := range []struct {
		name   string
		body   string
		want   pairing.Record
		writes int
		err    string
	}{
		{name: "schema 1", body: recordBody(1, "", ""), want: plain, writes: 3},
		{name: "schema 2", body: recordBody(2, "", ""), want: plain, writes: 3},
		{
			name:   "schema 3",
			body:   recordBody(3, `,"addresses":["127.0.0.9:8485"],"proof":"BwcH","toldAt":"2026-01-02T03:04:05Z"`, `,"refusedUnknownAt":"2026-01-02T03:04:05Z"`),
			writes: 3,
			want: with(func(r *pairing.Record) {
				r.Superseded[0].Addresses, r.Superseded[0].Proof, r.Superseded[0].ToldAt = addresses(t, "127.0.0.9:8485"), []byte{7, 7, 7}, at
				r.RefusedUnknownAt = at
			}),
		},
		{name: "schema 4 with a generation", body: recordBody(4, "", `,"generation":2`), want: with(func(r *pairing.Record) { r.Generation = 2 }), writes: 4},
		{
			name:   "schema 4 redirecting",
			body:   recordBody(4, "-", redirecting),
			writes: 4,
			want: func() pairing.Record {
				r := base
				r.Generation = 1
				r.Redirecting = &pairing.Redirecting{HandoverID: "ab12", Notice: notice, Entries: []pairing.Entry{
					{NodeID: nodeID(t, "0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f91"), Key: edgeKey, Dial: addresses(t, "203.0.113.7:8485")},
					{NodeID: nodeID(t, "0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f92"), Key: laterKey},
				}}
				return r
			}(),
		},
		{name: "schema 5", body: `{"schema":5}`, err: "schema 5, want 1 to 4"},
		{name: "a schema 1 removal", body: `{"schema":1,"removed":{}}`, err: "removed in a schema 1 record"},
		{name: "an unknown key", body: `{"schema":1,"later":true}`, err: `decode: json: unknown field "later"`},
		{name: "a schema 2 proof", body: recordBody(2, `,"proof":"BwcH"`, ""), err: "a schema 3 field in a schema 2 record"},
		{name: "schema 2 addresses", body: recordBody(2, `,"addresses":["127.0.0.2:8485"]`, ""), err: "a schema 3 field in a schema 2 record"},
		{name: "a schema 2 toldAt", body: recordBody(2, `,"toldAt":"2026-01-02T03:04:05Z"`, ""), err: "a schema 3 field in a schema 2 record"},
		{name: "a schema 3 generation", body: recordBody(3, "", `,"generation":1`), err: "a schema 4 field in a schema 3 record"},
		{name: "schema 3 redirecting", body: recordBody(3, "-", redirecting), err: "a schema 4 field in a schema 3 record"},
	} {
		t.Run(c.name, func(t *testing.T) { checkSchema(t, c.body, c.want, c.writes, c.err) })
	}
}

// checkSchema opens body as pairing.json: refused with refusal when set,
// else read as want, then written at schema writes and read back the same.
func checkSchema(t *testing.T, body string, want pairing.Record, writes int, refusal string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, pairing.RecordFile)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := pairing.Open(pairing.Config{DataDir: dir, Log: discard})
	if refusal != "" {
		if _, ok := errors.AsType[*pairing.RecordError](err); !ok || err.Error() != "pairing record "+path+": "+refusal {
			t.Fatalf("Open = %v, want a RecordError ending %q", err, refusal)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := p.Record(); !reflect.DeepEqual(got, want) {
		t.Fatalf("the record reads as %+v, want %+v", got, want)
	}

	p.Remember([]link.SupersededProof{{Key: laterKey, Proof: []byte{9}}})
	if got := record(t, dir)["schema"]; got != float64(writes) {
		t.Fatalf("pairing.json after a change is schema %v, want %d", got, writes)
	}
	reopened, err := pairing.Open(pairing.Config{DataDir: dir, Log: discard})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := reopened.Record()
	if want, _ := p.Record(); !reflect.DeepEqual(got, want) {
		t.Fatalf("the rewritten record reads as %+v, want %+v", got, want)
	}
}
