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

func (s *Service) ListAllOrgAccessLogsPaginated(page, pageSize int) (OrgAccessLogListResult, error) {
	page, pageSize = normalizeAccessLogPagination(page, pageSize)
	items, total, err := s.deps.Store.ListAllOrgAccessLogsPaginated(true, page, pageSize)
	if err != nil {
		return OrgAccessLogListResult{}, err
	}
	return OrgAccessLogListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *Service) HardDeleteOrgAccessLogs(ids []string) error {
	if len(ids) == 0 {
		return fmt.Errorf("no access logs selected")
	}
	return s.deps.Store.HardDeleteOrgAccessLogs(ids)
}
