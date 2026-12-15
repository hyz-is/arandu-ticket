package feature_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	ticket "github.com/hyz-is/arandu-ticket"
)

func withSharedNumbers(c *ticket.Config) {
	c.SharedNumbers = true
	c.VisitorTenant = queue
}

// counterRows reads the counter table as id, tenant and last number.
func counterRows(t *testing.T, w world) map[string]int64 {
	t.Helper()
	rows, err := w.sql.Query(`SELECT id, tenant_id, last_number FROM ticket_counters`)
	if err != nil {
		t.Fatalf("reading the counters: %v", err)
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var id, tenant string
		var last int64
		if err := rows.Scan(&id, &tenant, &last); err != nil {
			t.Fatal(err)
		}
		if id != tenant {
			t.Errorf("a counter has the key %q and the tenant %q", id, tenant)
		}
		out[id] = last
	}
	return out
}

func TestEveryTenantCountsFromOneWithoutSharedNumbers(t *testing.T) {
	t.Parallel()
	w := install(t)

	a := open(t, w, member("acme", "user-ana"), "primeiro", "x")
	b := open(t, w, member("globex", "user-gil"), "primeiro", "x")
	if a.Number != 1 || b.Number != 1 {
		t.Fatalf("two tenants got #%d and #%d, want #1 for each", a.Number, b.Number)
	}
	if rows := counterRows(t, w); len(rows) != 2 || rows["acme"] != 1 || rows["globex"] != 1 {
		t.Fatalf("the counters are %v, want one row per tenant", rows)
	}
}

func TestSharedNumbersGiveEveryTicketOfTheInstallationItsOwnNumber(t *testing.T) {
	t.Parallel()
	w := installWith(t, withSharedNumbers)

	first := open(t, w, member("acme", "user-ana"), "um", "x")
	second := open(t, w, member("globex", "user-gil"), "dois", "x")
	third := open(t, w, member("acme", "user-ana"), "tres", "x")
	if first.Number != 1 || second.Number != 2 || third.Number != 3 {
		t.Fatalf("the numbers are #%d, #%d and #%d, want #1, #2 and #3 across tenants", first.Number, second.Number, third.Number)
	}
	if first.TenantID != "acme" || second.TenantID != "globex" {
		t.Fatalf("the tickets are in %q and %q: the number must not move them", first.TenantID, second.TenantID)
	}

	rows := counterRows(t, w)
	if len(rows) != 1 || rows[ticket.SharedCounterTenant] != 3 {
		t.Fatalf("the counters are %v, want only %q at 3", rows, ticket.SharedCounterTenant)
	}

	// The customer reads the number the ticket was given.
	conv, err := w.tickets.Find(context.Background(), member("globex", "user-gil"), second.ID)
	if err != nil || conv.Ticket.Number != 2 {
		t.Fatalf("the customer reads %+v, %v; want #2", conv.Ticket, err)
	}
}

func TestSharedNumbersOpenedAtTheSameInstantNeverRepeat(t *testing.T) {
	t.Parallel()
	w := installWith(t, withSharedNumbers)

	const tenants, each = 4, 5
	var wg sync.WaitGroup
	for i := 0; i < tenants; i++ {
		who := member(fmt.Sprintf("tenant-%d", i), fmt.Sprintf("user-%d", i))
		for j := 0; j < each; j++ {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				if _, err := w.tickets.Open(context.Background(), who, ticket.OpenRequest{Subject: fmt.Sprintf("pedido %d", j), Body: "x"}, nil); err != nil {
					t.Errorf("opening: %v", err)
				}
			}(j)
		}
	}
	wg.Wait()

	var total, distinct int
	var highest int64
	if err := w.sql.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT number), MAX(number) FROM tickets`).Scan(&total, &distinct, &highest); err != nil {
		t.Fatal(err)
	}
	if total != tenants*each || distinct != total || highest != int64(total) {
		t.Fatalf("%d tickets with %d numbers up to #%d; want %d tickets with %d different numbers up to #%d", total, distinct, highest, tenants*each, tenants*each, tenants*each)
	}
	if rows := counterRows(t, w); rows[ticket.SharedCounterTenant] != int64(total) {
		t.Fatalf("the shared counter is %v, want %d", rows, total)
	}
}

func TestSharedNumbersKeepTheDuplicateCheckPerTenant(t *testing.T) {
	t.Parallel()
	w := installWith(t, withSharedNumbers)

	in := ticket.VisitorInput{Email: "bia@example.test", Subject: "Quero contratar", Body: "Vocês atendem em Recife?"}
	first := visit(t, w, in)
	again := visit(t, w, in)
	if first.Ticket == nil || !again.Duplicate || again.Ticket.ID != first.Ticket.ID {
		t.Fatalf("the same form twice answered %+v and %+v, want one ticket", first, again)
	}
	other := open(t, w, member("acme", "user-ana"), "Quero contratar", "Vocês atendem em Recife?")
	if other.Number != first.Ticket.Number+1 {
		t.Fatalf("another tenant's ticket is #%d after #%d, want the next number", other.Number, first.Ticket.Number)
	}
	if n := countTickets(t, w); n != 2 {
		t.Fatalf("%d tickets, want 2", n)
	}
}

func TestAnAdoptedTicketKeepsItsSharedNumber(t *testing.T) {
	t.Parallel()
	w := installWith(t, withSharedNumbers)
	ctx := context.Background()
	ana := member("acme", "user-ana")

	mine := open(t, w, ana, "da conta", "x")
	formed := visit(t, w, ticket.VisitorInput{Name: "Ana", Email: "ana@acme.test", Subject: "Antes da conta", Body: "Posso testar?"}).Ticket
	other := open(t, w, member("globex", "user-gil"), "de outra conta", "x")
	chatted := visit(t, w, ticket.VisitorInput{Name: "Ana", Email: "ana@acme.test", Origin: ticket.OriginWhatsApp, Thread: "+5581", Subject: "WhatsApp", Body: "Oi"}).Ticket
	if mine.Number != 1 || formed.Number != 2 || other.Number != 3 || chatted.Number != 4 {
		t.Fatalf("numbers before adopting are #%d #%d #%d #%d, want #1 to #4", mine.Number, formed.Number, other.Number, chatted.Number)
	}

	moved, err := w.tickets.AdoptVisitorTickets(ctx, ticket.Account{UserID: "user-ana", Tenant: "acme", Name: "Ana Souza", Email: "ana@acme.test"})
	if err != nil {
		t.Fatalf("adopting: %v", err)
	}
	if len(moved) != 2 || moved[0].ID != formed.ID || moved[0].Number != 2 || moved[1].ID != chatted.ID || moved[1].Number != 4 {
		t.Fatalf("adopted %+v; want the same tickets with #2 and #4", moved)
	}
	for _, s := range moved {
		if s.Tenant != "acme" {
			t.Errorf("an adopted ticket is in %q, want acme", s.Tenant)
		}
	}
	if rows := counterRows(t, w); len(rows) != 1 || rows[ticket.SharedCounterTenant] != 4 {
		t.Fatalf("the counters are %v: adopting must not spend a number", rows)
	}
	next := open(t, w, ana, "depois", "x")
	if next.Number != 5 {
		t.Fatalf("the next ticket is #%d, want #5", next.Number)
	}
}

func TestSharedNumbersRefuseTheCounterTenantAsARealOne(t *testing.T) {
	t.Parallel()

	cfg := ticket.Config{TeamTenant: ticket.SharedCounterTenant, SharedNumbers: true}
	if err := cfg.Validate(); err == nil {
		t.Fatal("the team's tenant was the counter's, and Validate accepted it")
	}
	cfg = ticket.Config{TeamTenant: realm, VisitorTenant: ticket.SharedCounterTenant, SharedNumbers: true}
	if err := cfg.Validate(); err == nil {
		t.Fatal("the visitors' tenant was the counter's, and Validate accepted it")
	}
	cfg = ticket.Config{TeamTenant: realm, VisitorTenant: queue, SharedNumbers: true}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("a valid configuration with shared numbers was refused: %v", err)
	}
}
