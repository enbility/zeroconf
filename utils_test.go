package zeroconf

import (
	"testing"

	"github.com/miekg/dns"
)

func TestInstanceNameEscaping(t *testing.T) {
	for _, instance := range []string{"Device v1.2", `back\slash`, "Café (2)"} {
		s := newServiceRecord(instance, "_http._tcp", "local")

		// the instance must stay a single label on the wire
		if n := dns.CountLabel(s.ServiceInstanceName()); n != 4 {
			t.Errorf("%q: expected 4 labels, got %d in %q", instance, n, s.ServiceInstanceName())
		}

		// names received from the wire must match the built name
		msg := new(dns.Msg)
		msg.SetQuestion(s.ServiceInstanceName(), dns.TypeSRV)
		buf, err := msg.Pack()
		if err != nil {
			t.Fatal(err)
		}
		if err := msg.Unpack(buf); err != nil {
			t.Fatal(err)
		}
		if got := msg.Question[0].Name; got != s.ServiceInstanceName() {
			t.Errorf("%q: received %q, built %q", instance, got, s.ServiceInstanceName())
		}

		if got := unescapeLabel(escapeLabel(instance)); got != instance {
			t.Errorf("%q: round trip gave %q", instance, got)
		}
	}
}
