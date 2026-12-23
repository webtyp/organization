package organization

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search narrows the logos to one profile when the caller names it (the profile's own form lists only its logo);
// without a profile it reads the tenant's logo, as the letterhead does.
func (p *Logo) Search(a crud.CurrentUser, filter *Logo, m *Module) ([]storage.Condition, error) {
	if filter.ProfileId == "" {
		return nil, nil
	}
	return []storage.Condition{storage.Eq(Logo_.ProfileId, filter.ProfileId)}, nil
}
