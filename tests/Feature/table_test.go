package feature_test

import (
	"reflect"
	"testing"

	"github.com/arandu-io/kyse/components"
	ticket "github.com/hyz-is/arandu-ticket"
)

// The data table of kyse says twenty-nine sentences and says the English under
// every one the screen leaves empty, so a screen that forgot one is a table in
// two languages. Every field of DataTableLines is a line of the catalogue, in
// each locale the package ships.
func TestTheDataTableSaysEverySentenceInTheScreensLanguage(t *testing.T) {
	t.Parallel()
	for _, locale := range ticket.Locales() {
		w := installWith(t, func(c *ticket.Config) { c.Locale = locale })
		lines := ticket.Screen{Labels: w.module.Labels()}.TableLines()
		value := reflect.ValueOf(lines)
		for i := 0; i < value.NumField(); i++ {
			if value.Field(i).String() == "" {
				t.Errorf("%s: the table says nothing for %s", locale, value.Type().Field(i).Name)
			}
		}
	}
}

// The state a list hands the table carries what the request asked for, so every
// control of the table keeps it: the search, the statuses, the order and the
// page. A list nobody ordered shows the latest change first.
func TestTheListsHandTheTableTheStateOfTheRequest(t *testing.T) {
	t.Parallel()
	customer := ticket.IndexPageData{Query: "imagem", Statuses: []string{"open"}, CurrentPage: 2, PerPage: 25}
	values := customer.TableState().Values(ticketChange())
	if values.Get("q") != "imagem" || values.Get("status") != "open" || values.Get("page") != "2" {
		t.Fatalf("the customer's state is %v", values)
	}
	if state := customer.TableState(); state.SortKey() != "updated_at" || state.SortDir() != "desc" {
		t.Fatalf("a list nobody ordered is ordered by %s %s", state.SortKey(), state.SortDir())
	}

	team := ticket.TeamIndexPageData{Statuses: []string{"waiting_team"}, Priorities: []string{"urgent"}, Assignee: "none", SortKey: "number", SortDir: "asc", CurrentPage: 1, PerPage: 25}
	values = team.TableState().Values(ticketChange())
	if values.Get("status") != "waiting_team" || values.Get("priority") != "urgent" || values.Get("assignee") != "none" || values.Get("sort") != "number" || values.Get("dir") != "asc" {
		t.Fatalf("the team's state is %v", values)
	}
}

// ticketChange is the zero step: the state in force.
func ticketChange() components.DataTableChange { return components.DataTableChange{} }
