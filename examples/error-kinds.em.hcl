# A withdrawal has two refusals. Each has a reason for people and a stable
# name for software.

board {
  workflows = [
    workflow.withdraw_money,
  ]
}

actor "account_holder" {
  auth_required = true
}

bounded_context "banking" {
  field_type "account_id" {
    type         = "UUID"
    id_attribute = true
  }

  field_type "amount" {
    type = "Decimal"
  }

  aggregate "account" {
    identity = field_type.account_id
  }

  event "money_deposited" {
    aggregate = aggregate.account
    fields    = [field_type.account_id, field_type.amount]
  }

  event "money_withdrawn" {
    aggregate = aggregate.account
    fields    = [field_type.account_id, field_type.amount]
  }

  event "account_closed" {
    aggregate = aggregate.account
    fields    = [field_type.account_id]
  }
}

state_change "withdraw_money" {
  screen "withdrawal_form" {
    actor  = actor.account_holder
    fields = [field_type.banking.account_id, field_type.banking.amount]
    to     = [command.withdraw_money]
  }

  command "withdraw_money" {
    fields = [field_type.banking.account_id, field_type.banking.amount]
    to     = [event.banking.money_withdrawn]
  }

  scenario "covered_withdrawal_succeeds" {
    case = "happy_path"

    given {
      event = event.banking.money_deposited
    }

    when {
      command = command.withdraw_money
    }

    then {
      event = event.banking.money_withdrawn
    }
  }

  scenario "withdrawal_above_balance_is_refused" {
    case = "limit"

    given {
      event = event.banking.money_deposited
    }

    when {
      command = command.withdraw_money
    }

    then {
      error      = "The withdrawal exceeds the balance."
      error_kind = "insufficient_funds"
    }
  }

  scenario "withdrawal_without_deposit_is_refused" {
    case = "refused_input"

    when {
      command = command.withdraw_money
    }

    then {
      error      = "The account holds no money yet."
      error_kind = "insufficient_funds"
    }
  }

  scenario "withdrawal_from_closed_account_is_refused" {
    case = "state_violation"

    given {
      event = event.banking.account_closed
    }

    when {
      command = command.withdraw_money
    }

    then {
      error      = "A closed account allows no withdrawal."
      error_kind = "account_closed"
    }
  }
}
