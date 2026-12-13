package application

import "contractors-platform/backend/internal/modules/dashboard/domain"

const activityPage = 50
const activityPageCap = 20

// ChangesSince returns activity newer than lastID, oldest first, and the newest id on the log.
// An empty lastID with includeExisting false records the current head and returns no items.
// An unknown lastID returns no items and the current head, so the caller can resume from now.
func (service *Service) ChangesSince(contractorID, lastID string, includeExisting bool) ([]domain.ActivityItem, string, error) {
	if _, found, err := service.sources.Plans.Plan(contractorID); err != nil {
		return nil, "", err
	} else if !found {
		return nil, "", domain.ErrContractorNotFound
	}
	if lastID != "" {
		peek, err := service.sources.Charges.Activity(contractorID, domain.ActivityCursor{}, 1)
		if err != nil {
			return nil, "", err
		}
		if len(peek) == 0 {
			return nil, "", nil
		}
		if peek[0].ID == lastID {
			return nil, lastID, nil
		}
	}
	var cursor domain.ActivityCursor
	var newer []domain.ActivityItem
	latest := ""
	seen := lastID == "" && includeExisting
	for pageNumber := 0; pageNumber < activityPageCap; pageNumber++ {
		page, err := service.Activity(contractorID, cursor, activityPage)
		if err != nil {
			return nil, "", err
		}
		if len(page.Items) == 0 {
			break
		}
		if latest == "" {
			latest = page.Items[0].ID
		}
		if lastID == "" && !includeExisting {
			return nil, latest, nil
		}
		for _, item := range page.Items {
			if item.ID == lastID {
				seen = true
				break
			}
			newer = append(newer, item)
		}
		if seen || page.Next == nil {
			break
		}
		cursor = *page.Next
	}
	if !seen {
		return nil, latest, nil
	}
	for left, right := 0, len(newer)-1; left < right; left, right = left+1, right-1 {
		newer[left], newer[right] = newer[right], newer[left]
	}
	return newer, latest, nil
}
