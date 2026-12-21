package organization

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Create accepts the organisation's data only once per tenant: after that they are edited, never added again.
func (p *Profile) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	exists := false
	if err := tx.ReadAll(func() model.Model { return &Profile{} }, crud.Query{Limit: 1}, func(model.Model) { exists = true }); err != nil {
		return crud.RuleAnswer{}, err
	}
	if exists {
		return crud.RuleAnswer{}, ErrProfileExists
	}
	return crud.ApplyAndPublish(), nil
}
