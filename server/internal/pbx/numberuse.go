package pbx

import (
	"context"
	"fmt"
)

// numberTables are the tables whose rows a phone dials by number. Each table only has a UNIQUE
// number of its own, so two different kinds (a ring group and an on-call team, say) could share
// one number; Asterisk then keeps the first and the second can never be reached.
var numberTables = []string{"extensions", "ring_groups", "queues", "conferences", "oncall_teams"}

// numberInUse reports whether number is used by another dialable item than row id of table.
func (r *Repo) numberInUse(ctx context.Context, number, table string, id int64) (bool, error) {
	for _, t := range numberTables {
		q := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE number = ?`, t)
		args := []any{number}
		if t == table {
			q += ` AND id != ?`
			args = append(args, id)
		}
		var n int
		if err := r.DB.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
			return false, err
		}
		if n > 0 {
			return true, nil
		}
	}
	return false, nil
}

// checkNumberFree returns a field error when number is already used by another dialable item.
func (r *Repo) checkNumberFree(ctx context.Context, number, table string, id int64) error {
	used, err := r.numberInUse(ctx, number, table, id)
	if err != nil {
		return err
	}
	if used {
		return invalid("duplicate", "number")
	}
	return nil
}
