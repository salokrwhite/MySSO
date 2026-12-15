package accesscontrol

import "fmt"

func normalizeAccessLogPagination(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	switch pageSize {
	case 10, 20, 50, 100:
	default:
		pageSize = 10
	}
	return page, pageSize
}

func (s *Service) ListAllDeveloperAccessLogsPaginated(page, pageSize int) (DeveloperAccessLogListResult, error) {
	page, pageSize = normalizeAccessLogPagination(page, pageSize)
	items, total, err := s.deps.Store.ListAllDeveloperAccessLogsPaginated(true, page, pageSize)
	if err != nil {
		return DeveloperAccessLogListResult{}, err
	}
	return DeveloperAccessLogListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *Service) HardDeleteDeveloperAccessLogs(ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no access logs selected")
	}
	return s.deps.Store.HardDeleteDeveloperAccessLogs(ids)
}
