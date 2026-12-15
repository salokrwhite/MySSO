package memory

import (
	"strings"
	"time"

	"mysso/backend/internal/domain"
)

func (s *MemoryStore) SaveMagicLinkChallengeWithinDailyLimit(challenge domain.MagicLinkChallenge, startAt, endAt time.Time, limit int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(challenge.Email))
	challenge.Email = email
	if challenge.CreatedAt.IsZero() {
		challenge.CreatedAt = time.Now().UTC()
	}
	if challenge.Status == "" {
		challenge.Status = domain.MagicLinkStatusPending
	}

	if limit > 0 {
		count := 0
		for _, code := range s.emailCodes {
			if strings.EqualFold(code.Email, email) && !code.CreatedAt.Before(startAt) && code.CreatedAt.Before(endAt) {
				count++
			}
		}
		for _, item := range s.magicLinkChallenges {
			if strings.EqualFold(item.Email, email) && !item.CreatedAt.Before(startAt) && item.CreatedAt.Before(endAt) {
				count++
			}
		}
		if count >= limit {
			return false, nil
		}
	}

	now := challenge.CreatedAt
	for hash, item := range s.magicLinkChallenges {
		if strings.EqualFold(item.Email, email) && strings.TrimSpace(item.TargetOrgID) == strings.TrimSpace(challenge.TargetOrgID) && item.ConsumedAt == nil {
			consumed := now
			item.Status = domain.MagicLinkStatusConsumed
			item.ConsumedAt = &consumed
			s.magicLinkChallenges[hash] = item
		}
	}
	s.magicLinkChallenges[challenge.TokenHash] = challenge
	return true, nil
}

func (s *MemoryStore) GetLatestMagicLinkChallenge(email string) (domain.MagicLinkChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	email = strings.ToLower(strings.TrimSpace(email))
	var latest domain.MagicLinkChallenge
	found := false
	for _, item := range s.magicLinkChallenges {
		if !strings.EqualFold(item.Email, email) {
			continue
		}
		if !found || item.CreatedAt.After(latest.CreatedAt) {
			latest = item
			found = true
		}
	}
	if !found {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	return latest, nil
}

func (s *MemoryStore) GetMagicLinkChallengeByTokenHash(tokenHash string) (domain.MagicLinkChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tokenHash = strings.TrimSpace(tokenHash)
	item, ok := s.magicLinkChallenges[tokenHash]
	if !ok {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	return item, nil
}

func (s *MemoryStore) GetMagicLinkChallengeByPollTokenHash(pollTokenHash string) (domain.MagicLinkChallenge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pollTokenHash = strings.TrimSpace(pollTokenHash)
	if pollTokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	for _, item := range s.magicLinkChallenges {
		if item.PollTokenHash == pollTokenHash {
			return item, nil
		}
	}
	return domain.MagicLinkChallenge{}, ErrNotFound
}

func (s *MemoryStore) ApproveMagicLinkChallenge(tokenHash, approvedIP string, now time.Time) (domain.MagicLinkChallenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tokenHash = strings.TrimSpace(tokenHash)
	item, ok := s.magicLinkChallenges[tokenHash]
	if !ok {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	nowUTC := now.UTC()
	if item.Status != domain.MagicLinkStatusPending || item.ConsumedAt != nil || nowUTC.After(item.ExpiresAt) {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	item.Status = domain.MagicLinkStatusApproved
	item.ApprovedAt = &nowUTC
	item.ApprovedIP = strings.TrimSpace(approvedIP)
	s.magicLinkChallenges[tokenHash] = item
	return item, nil
}

func (s *MemoryStore) RejectMagicLinkChallenge(tokenHash, rejectedIP string, now time.Time) (domain.MagicLinkChallenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tokenHash = strings.TrimSpace(tokenHash)
	item, ok := s.magicLinkChallenges[tokenHash]
	if !ok {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	nowUTC := now.UTC()
	if item.Status != domain.MagicLinkStatusPending || item.ConsumedAt != nil || nowUTC.After(item.ExpiresAt) {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	item.Status = domain.MagicLinkStatusRejected
	item.ConsumedAt = &nowUTC
	item.ApprovedIP = strings.TrimSpace(rejectedIP)
	s.magicLinkChallenges[tokenHash] = item
	return item, nil
}

func (s *MemoryStore) ConsumeApprovedMagicLinkChallenge(pollTokenHash string, now time.Time) (domain.MagicLinkChallenge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	pollTokenHash = strings.TrimSpace(pollTokenHash)
	if pollTokenHash == "" {
		return domain.MagicLinkChallenge{}, ErrNotFound
	}
	nowUTC := now.UTC()
	for hash, item := range s.magicLinkChallenges {
		if item.PollTokenHash != pollTokenHash {
			continue
		}
		if item.Status != domain.MagicLinkStatusApproved || item.ConsumedAt != nil || nowUTC.After(item.ExpiresAt) {
			return domain.MagicLinkChallenge{}, ErrNotFound
		}
		item.Status = domain.MagicLinkStatusConsumed
		item.ConsumedAt = &nowUTC
		s.magicLinkChallenges[hash] = item
		return item, nil
	}
	return domain.MagicLinkChallenge{}, ErrNotFound
}
