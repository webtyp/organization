package organization

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Create accepts one logo per tenant: to change it, the current one is deleted first.
func (p *Logo) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	exists := false
	if err := tx.ReadAll(func() model.Model { return &Logo{} }, crud.Query{Limit: 1}, func(model.Model) { exists = true }); err != nil {
		return crud.RuleAnswer{}, err
	}
	if exists {
		return crud.RuleAnswer{}, ErrLogoExists
	}
	return crud.ApplyAndPublish(), nil
}
