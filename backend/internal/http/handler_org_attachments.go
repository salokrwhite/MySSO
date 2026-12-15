package http

import (
	"archive/zip"
	"bytes"
	"fmt"
	"hash/fnv"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "golang.org/x/image/webp"

	"mysso/backend/internal/domain"
)

const (
	maxOrgAttachmentBytes       = 10 << 20 // 10 MB per file
	maxOrgAttachmentOverhead    = 256 << 10
	maxOrgAttachmentsCount      = 3
	maxUserStoredOrgAttachments = 6
	maxZipUncompressedBytes     = 100 << 20 // 100 MB anti-zip-bomb limit
	maxZipEntries               = 200
	orgAttachmentDir            = "data/org_app_attachments"
)

var safeOrgAttachmentIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{8,120}\.(pdf|png|jpg|webp|zip|rar|7z)$`)

var orgAttachmentUploadStripes [64]sync.Mutex

func lockOrgAttachmentUser(userID string) func() {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.TrimSpace(userID)))
	mu := &orgAttachmentUploadStripes[h.Sum32()%64]
	mu.Lock()
	return mu.Unlock
}

func sanitizeAttachmentDisplayName(raw string) string {
	base := filepath.Base(strings.TrimSpace(raw))
	base = strings.Map(func(r rune) rune {
		if r < 32 || r == '"' || r == '\\' || r == '/' || r == '\x7f' {
			return -1
		}
		return r
	}, base)
	if base == "" || base == "." || base == ".." {
		return "attachment"
	}
	if len([]rune(base)) > 120 {
		base = string([]rune(base)[:120])
	}
	return base
}

func detectSafeAttachmentType(data []byte) (ext string, mimeType string, err error) {
	if len(data) < 8 {
		return "", "", fmt.Errorf("attachment file is empty or corrupted")
	}
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		return "pdf", "application/pdf", nil
	}
	if bytes.HasPrefix(data, []byte{0x50, 0x4b, 0x03, 0x04}) ||
		bytes.HasPrefix(data, []byte{0x50, 0x4b, 0x05, 0x06}) ||
		bytes.HasPrefix(data, []byte{0x50, 0x4b, 0x07, 0x08}) {
		zr, zErr := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if zErr != nil {
			return "", "", fmt.Errorf("invalid zip archive")
		}
		if len(zr.File) > maxZipEntries {
			return "", "", fmt.Errorf("zip archive contains too many files")
		}
		var totalUncompressed uint64
		var actualUncompressed int64
		for _, f := range zr.File {
			if f.UncompressedSize64 > maxZipUncompressedBytes || totalUncompressed > maxZipUncompressedBytes-f.UncompressedSize64 {
				return "", "", fmt.Errorf("zip archive uncompressed size exceeds limit")
			}
			totalUncompressed += f.UncompressedSize64
			rc, openErr := f.Open()
			if openErr != nil {
				return "", "", fmt.Errorf("invalid zip archive entry")
			}
			remaining := int64(maxZipUncompressedBytes) - actualUncompressed
			n, copyErr := io.Copy(io.Discard, io.LimitReader(rc, remaining+1))
			_ = rc.Close()
			if copyErr != nil {
				return "", "", fmt.Errorf("invalid zip archive stream")
			}
			actualUncompressed += n
			if actualUncompressed > int64(maxZipUncompressedBytes) {
				return "", "", fmt.Errorf("zip archive uncompressed size exceeds limit")
			}
		}
		return "zip", "application/zip", nil
	}
	if bytes.HasPrefix(data, []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x00}) ||
		bytes.HasPrefix(data, []byte{0x52, 0x61, 0x72, 0x21, 0x1a, 0x07, 0x01, 0x00}) {
		return "rar", "application/vnd.rar", nil
	}
	if bytes.HasPrefix(data, []byte{0x37, 0x7a, 0xbc, 0xaf, 0x27, 0x1c}) {
		return "7z", "application/x-7z-compressed", nil
	}
	validateAttachmentImageConfig := func(label string) error {
		cfg, _, decErr := image.DecodeConfig(bytes.NewReader(data))
		if decErr != nil {
			return fmt.Errorf("invalid %s image file", label)
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || int64(cfg.Width)*int64(cfg.Height) > 25_000_000 {
			return fmt.Errorf("%s image dimensions exceed limit", label)
		}
		return nil
	}
	detected := http.DetectContentType(data)
	switch detected {
	case "image/png":
		if err := validateAttachmentImageConfig("png"); err != nil {
			return "", "", err
		}
		return "png", "image/png", nil
	case "image/jpeg":
		if err := validateAttachmentImageConfig("jpeg"); err != nil {
			return "", "", err
		}
		return "jpg", "image/jpeg", nil
	case "image/webp":
		if err := validateAttachmentImageConfig("webp"); err != nil {
			return "", "", err
		}
		return "webp", "image/webp", nil
	default:
		return "", "", fmt.Errorf("unsupported attachment format; only PDF, PNG, JPG, WEBP, ZIP, RAR, and 7Z are allowed")
	}
}

func orgAttachmentOwnerPrefix(userID string) string {
	clean := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, strings.TrimSpace(userID))
	if clean == "" {
		clean = "user"
	}
	return clean + "__"
}

func enforceUserOrgAttachmentStorageQuota(user domain.User) error {
	entries, err := os.ReadDir(orgAttachmentDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	prefix := orgAttachmentOwnerPrefix(user.ID)
	referenced := map[string]struct{}{}
	if user.OrgCreationApplication != nil {
		for _, item := range user.OrgCreationApplication.Attachments {
			referenced[strings.TrimSpace(item.ID)] = struct{}{}
		}
	}
	type storedFile struct {
		name    string
		modTime time.Time
		inUse   bool
	}
	userFiles := make([]storedFile, 0, 8)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		info, infoErr := entry.Info()
		var modTime time.Time
		if infoErr == nil {
			modTime = info.ModTime()
		}
		_, inUse := referenced[entry.Name()]
		userFiles = append(userFiles, storedFile{
			name:    entry.Name(),
			modTime: modTime,
			inUse:   inUse,
		})
	}
	if len(userFiles) < maxUserStoredOrgAttachments {
		return nil
	}
	sort.Slice(userFiles, func(i, j int) bool {
		return userFiles[i].modTime.Before(userFiles[j].modTime)
	})
	remaining := len(userFiles)
	for _, item := range userFiles {
		if remaining < maxUserStoredOrgAttachments {
			break
		}
		if item.inUse {
			continue
		}
		if rmErr := os.Remove(filepath.Join(orgAttachmentDir, item.name)); rmErr == nil {
			remaining--
		}
	}
	if remaining >= maxUserStoredOrgAttachments {
		return fmt.Errorf("attachment upload quota reached; please submit or remove existing files")
	}
	return nil
}

func cleanupUnreferencedUserOrgAttachments(userID string, keep []domain.OrgCreationAttachment) {
	entries, err := os.ReadDir(orgAttachmentDir)
	if err != nil {
		return
	}
	prefix := orgAttachmentOwnerPrefix(userID)
	keepSet := make(map[string]struct{}, len(keep))
	for _, item := range keep {
		keepSet[strings.TrimSpace(item.ID)] = struct{}{}
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		if _, ok := keepSet[entry.Name()]; ok {
			continue
		}
		_ = os.Remove(filepath.Join(orgAttachmentDir, entry.Name()))
	}
}

func (s *Server) handleUploadOrgApplicationAttachment(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	if user.AccountType == domain.AccountTypeManaged {
		c.JSON(http.StatusForbidden, gin.H{"error": "managed accounts cannot self-create organizations"})
		return
	}
	if s.services.Org.CanUserCreateOrganization(user) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "organization creation permission already granted"})
		return
	}
	if user.OrgCreationApplication != nil && user.OrgCreationApplication.Status == "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "organization creation application is already pending review"})
		return
	}
	if !s.allowRateLimited(c, "org_attachment_upload:"+user.ID, 10, 10*time.Minute) {
		return
	}
	unlock := lockOrgAttachmentUser(user.ID)
	defer unlock()
	if quotaErr := enforceUserOrgAttachmentStorageQuota(user); quotaErr != nil {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": quotaErr.Error()})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxOrgAttachmentBytes+maxOrgAttachmentOverhead)
	if err := c.Request.ParseMultipartForm(maxOrgAttachmentBytes); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "request body too large") {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "attachment exceeds 10MB limit"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse upload form"})
		return
	}
	if c.Request.MultipartForm != nil {
		defer func() { _ = c.Request.MultipartForm.RemoveAll() }()
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "attachment file is required"})
		return
	}
	if fileHeader.Size > maxOrgAttachmentBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "attachment exceeds 10MB limit"})
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read uploaded file"})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxOrgAttachmentBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read uploaded file"})
		return
	}
	if int64(len(data)) > maxOrgAttachmentBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "attachment exceeds 10MB limit"})
		return
	}

	ext, mimeType, err := detectSafeAttachmentType(data)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := os.MkdirAll(orgAttachmentDir, 0o700); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to prepare attachment storage"})
		return
	}
	attachmentID := fmt.Sprintf("%s%s.%s", orgAttachmentOwnerPrefix(user.ID), strings.ReplaceAll(uuid.NewString(), "-", ""), ext)
	targetPath := filepath.Join(orgAttachmentDir, attachmentID)
	if err := os.WriteFile(targetPath, data, 0o600); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save attachment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"attachment": domain.OrgCreationAttachment{
			ID:       attachmentID,
			Name:     sanitizeAttachmentDisplayName(fileHeader.Filename),
			Size:     int64(len(data)),
			MimeType: mimeType,
		},
	})
}

func validateUserOrgAttachments(userID string, raw []domain.OrgCreationAttachment) ([]domain.OrgCreationAttachment, error) {
	if len(raw) > maxOrgAttachmentsCount {
		return nil, fmt.Errorf("at most 3 attachments are allowed")
	}
	ownerPrefix := orgAttachmentOwnerPrefix(userID)
	seen := map[string]struct{}{}
	out := make([]domain.OrgCreationAttachment, 0, len(raw))
	for _, item := range raw {
		id := strings.TrimSpace(item.ID)
		if !safeOrgAttachmentIDPattern.MatchString(id) || !strings.HasPrefix(id, ownerPrefix) {
			return nil, fmt.Errorf("invalid attachment reference")
		}
		if _, dup := seen[id]; dup {
			continue
		}
		info, err := os.Stat(filepath.Join(orgAttachmentDir, id))
		if err != nil || info.IsDir() || info.Size() > maxOrgAttachmentBytes {
			return nil, fmt.Errorf("attachment file not found")
		}
		seen[id] = struct{}{}
		mimeType := mime.TypeByExtension(filepath.Ext(id))
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		out = append(out, domain.OrgCreationAttachment{
			ID:       id,
			Name:     sanitizeAttachmentDisplayName(item.Name),
			Size:     info.Size(),
			MimeType: mimeType,
		})
	}
	return out, nil
}

func (s *Server) handleDownloadOrgApplicationAttachment(c *gin.Context) {
	user := c.MustGet("user").(domain.User)
	attachmentID := strings.TrimSpace(c.Param("id"))
	if !safeOrgAttachmentIDPattern.MatchString(attachmentID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment reference"})
		return
	}

	isOwner := strings.HasPrefix(attachmentID, orgAttachmentOwnerPrefix(user.ID))
	isReviewer := false
	if !isOwner {
		_, platformPerms := s.services.RBAC.ResolvePlatformRolesAndPermissions(user)
		for _, p := range platformPerms {
			if p == domain.PermPlatformWildcard || p == domain.PermPlatformOrgsRead || p == domain.PermPlatformOrgsWrite {
				isReviewer = true
				break
			}
		}
	}
	if !isOwner && !isReviewer {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	filePath := filepath.Join(orgAttachmentDir, attachmentID)
	if _, err := os.Stat(filePath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "attachment file not found"})
		return
	}

	var storedDisplayName string
	if isOwner {
		if user.OrgCreationApplication != nil {
			for _, att := range user.OrgCreationApplication.Attachments {
				if strings.TrimSpace(att.ID) == attachmentID {
					storedDisplayName = att.Name
					break
				}
			}
		}
	} else {
		// Reviewer download: verify attachment is referenced by an actual stored application and use its DB filename.
		referenced := false
		if apps, listErr := s.services.Org.ListOrgCreationApplications(""); listErr == nil {
			for _, applicant := range apps {
				if applicant.OrgCreationApplication == nil {
					continue
				}
				for _, att := range applicant.OrgCreationApplication.Attachments {
					if strings.TrimSpace(att.ID) == attachmentID {
						referenced = true
						storedDisplayName = att.Name
						break
					}
				}
				if referenced {
					break
				}
			}
		}
		if !referenced {
			c.JSON(http.StatusNotFound, gin.H{"error": "attachment file not found"})
			return
		}
	}

	actualExt := strings.ToLower(filepath.Ext(attachmentID))
	rawDownloadName := storedDisplayName
	if rawDownloadName == "" && isOwner {
		rawDownloadName = c.Query("name")
	}
	downloadName := sanitizeAttachmentDisplayName(rawDownloadName)
	if downloadName == "attachment" {
		downloadName = attachmentID
	} else if strings.ToLower(filepath.Ext(downloadName)) != actualExt {
		downloadName += actualExt
	}
	contentType := mime.TypeByExtension(filepath.Ext(attachmentID))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", downloadName))
	c.File(filePath)
}

func removeOrgAttachments(attachments []domain.OrgCreationAttachment) int {
	removed := 0
	for _, item := range attachments {
		id := strings.TrimSpace(item.ID)
		if !safeOrgAttachmentIDPattern.MatchString(id) {
			continue
		}
		if err := os.Remove(filepath.Join(orgAttachmentDir, id)); err == nil {
			removed++
		}
	}
	return removed
}
