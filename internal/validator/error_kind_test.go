package validator

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestErrorKind_AcceptanceTable follows section 5 of spec RFC 0011. Each case
// edits examples/error-kinds.em.hcl and states the core error codes that the
// edit must give.
func TestErrorKind_AcceptanceTable(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "examples", "error-kinds.em.hcl"))
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	const (
		kind      = `error_kind = "account_closed"`
		givenStep = "given {\n      event = event.banking.account_closed\n"
		whenStep  = "when {\n      command = command.withdraw_money\n"
		thenEvent = "then {\n      event = event.banking.money_withdrawn\n"
		attribute = "      error_kind = \"account_closed\"\n"
	)
	automation := func(scenario string) string {
		return `automation "review_accounts" {
  readmodel "closed_accounts" {
    question = "Which closed accounts wait for a review?"
    from     = [event.banking.account_closed]
    to       = [processor.reviewer]
  }

  processor "reviewer" {
    to = [command.review_account]
  }

  command "review_account" {}

  scenario "review" {
` + scenario + `
  }
}`
	}

	tests := []struct {
		name  string
		edits []edit
		want  []string
	}{
		{name: "equal kinds with different texts are valid"},
		{name: "another text keeps the step valid", edits: []edit{{"A closed account allows no withdrawal.", "This account is closed."}}},
		{name: "error step without a kind", edits: []edit{{attribute, ""}}},
		{name: "state_view scenario", edits: []edit{{"", `state_view "accounts" {
  readmodel "accounts" {
    question = "Which accounts are open?"
    from     = [event.banking.account_closed]
  }

  scenario "view_fails" {
    given { event = event.banking.account_closed }
    then {
      error      = "The list is not available."
      error_kind = "list_unavailable"
    }
  }
}`}}},
		{name: "automation view form", edits: []edit{{"", automation(`    given { event = event.banking.account_closed }
    then {
      error      = "The list is not available."
      error_kind = "list_unavailable"
    }`)}}},
		{name: "automation action form", edits: []edit{{"", automation(`    when { processor = processor.reviewer }
    then {
      error      = "No reviewer is available."
      error_kind = "no_reviewer"
    }`)}}},

		{name: "kind that is not lower snake case", edits: []edit{{kind, `error_kind = "Account Closed"`}}, want: []string{"EM003"}},
		{name: "empty kind", edits: []edit{{kind, `error_kind = ""`}}, want: []string{"EM003"}},
		{name: "kind that is a Boolean", edits: []edit{{kind, `error_kind = true`}}, want: []string{"EM007"}},
		{name: "null kind", edits: []edit{{kind, `error_kind = null`}}, want: []string{"EM007"}},

		{name: "kind on a given event step", edits: []edit{{givenStep, givenStep + attribute}}, want: []string{"EM304"}},
		{name: "kind on a when command step", edits: []edit{{whenStep, whenStep + attribute}}, want: []string{"EM304"}},
		{name: "kind on a then event step", edits: []edit{{thenEvent, thenEvent + attribute}}, want: []string{"EM304"}},
		{name: "kind on a legal then command step", edits: []edit{{"", automation(`    when { processor = processor.reviewer }
    then {
      command    = command.review_account
      error_kind = "no_reviewer"
    }`)}}, want: []string{"EM304"}},

		{name: "error target on a given step", edits: []edit{{givenStep, "given {\n      error = \"Closed.\"\n" + attribute}}, want: []string{"EM303"}},
		{name: "then command in a state_change scenario", edits: []edit{{thenEvent, "then {\n      command = command.withdraw_money\n" + attribute}}, want: []string{"EM303"}},
		{name: "step without a target", edits: []edit{{`      error      = "A closed account allows no withdrawal."` + "\n", ""}}, want: []string{"EM302"}},
		{name: "step with two targets", edits: []edit{{kind, kind + "\n      event = event.banking.money_withdrawn"}}, want: []string{"EM302"}},

		{name: "kind on an invalid transition", edits: []edit{{"", `lifecycle "account" {
  aggregate = aggregate.banking.account

  state "closed" {
    end = true
  }

  invalid_transition "withdraw_from_closed" {
    command    = command.withdraw_money.withdraw_money
    reason     = "A closed account allows no withdrawal."
    error_kind = "account_closed"
    before     = [state.closed]
  }
}`}}, want: []string{"EM000"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			edited := applyEdits(t, string(source), test.edits)
			diagnostics := ValidateSourceWithProfile("error-kinds.em.hcl", []byte(edited), Valid)
			if got := coreErrorCodes(diagnostics); !slices.Equal(got, test.want) {
				t.Fatalf("core error codes = %v, want %v\n%s", got, test.want, diagnostics.Error())
			}
		})
	}
}
