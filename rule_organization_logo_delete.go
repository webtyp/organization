package organization

import "webtyp.com/crud"

// Delete lets whoever edits the profile take the logo away, so it can be replaced: rbac already decided who may.
func (p *Logo) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	return crud.ApplyAndPublish(), nil
}
