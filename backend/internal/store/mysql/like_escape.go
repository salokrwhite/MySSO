package mysql

import "strings"

const defaultSQLInBatchSize = 500

func escapeLikePattern(raw string) string {
	if raw == "" {
		return ""
	}
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(raw)
}

func chunkStrings(items []string, batchSize int) [][]string {
	if batchSize <= 0 {
		batchSize = defaultSQLInBatchSize
	}
	clean := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, raw := range items {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		clean = append(clean, trimmed)
	}
	if len(clean) == 0 {
		return nil
	}
	chunks := make([][]string, 0, (len(clean)+batchSize-1)/batchSize)
	for i := 0; i < len(clean); i += batchSize {
		end := i + batchSize
		if end > len(clean) {
			end = len(clean)
		}
		chunks = append(chunks, clean[i:end])
	}
	return chunks
}
