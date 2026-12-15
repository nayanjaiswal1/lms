package profile

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/storage"
)

const (
	maxAvatarBytes   = 5 << 20
	avatarOutputSize = 256
	avatarKeyPrefix  = "avatars"
)

var (
	slugNonAlphaNum = regexp.MustCompile(`[^a-z0-9-]+`)
	slugMultiHyphen = regexp.MustCompile(`-{2,}`)
	handlePattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{3,30}$`)
)

const (
	maxNameLength = 100
	maxRoleLength = 100
)

type Service struct {
	repo      *Repo
	storage   storage.StorageClient
	cfg       *config.Config
	certsRepo *certificates.Repo
	ai        llm.LLMProvider
}

func NewService(repo *Repo, store storage.StorageClient, cfg *config.Config, certsRepo *certificates.Repo, aiProvider llm.LLMProvider) *Service {
	return &Service{repo: repo, storage: store, cfg: cfg, certsRepo: certsRepo, ai: aiProvider}
}

func (s *Service) GetMyProfile(ctx context.Context, userID string) (*Profile, error) {
	prof, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get my profile: %w", err)
	}

	skills, err := s.repo.GetSkills(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get skills: %w", err)
	}
	prof.Skills = skills

	socialLinks, err := s.repo.GetSocialLinks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get social links: %w", err)
	}
	prof.SocialLinks = socialLinks

	stats, err := s.repo.GetStats(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get stats: %w", err)
	}
	prof.Stats = stats

	prof.CompletionScore = computeCompletion(prof)
	return prof, nil
}

var ErrInvalidLastPage = errors.New("profile: last page must be a relative path of at most 512 characters")

func validLastPage(path string) bool {
	return strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") && len(path) <= 512 && !strings.ContainsAny(path, "\\\r\n")
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, input UpdateProfileInput) (*Profile, error) {
	input = normalizeProfileInput(input)
	var currentHandle *string
	if input.DisplayName != nil {
		current, err := s.repo.GetProfile(ctx, userID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("profile: read current handle: %w", err)
		}
		if current != nil {
			currentHandle = current.DisplayName
		}
	}
	if err := validateProfileInput(input, currentHandle); err != nil {
		return nil, err
	}

	if input.Name != nil {
		locked, err := s.repo.GetLockedFields(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("profile: check locked fields: %w", err)
		}
		for _, f := range locked {
			if f == "full_name" || f == "name" {
				return nil, ErrFieldLocked
			}
		}
	}

	hasSocialLinks := input.LinkedIn != nil || input.GitHub != nil || input.Portfolio != nil

	var slug string
	if handleChanged(input.DisplayName, currentHandle) && *input.DisplayName != "" {
		var err error
		slug, err = s.generateSlug(ctx, *input.DisplayName)
		if err != nil {
			return nil, fmt.Errorf("profile: generate slug: %w", err)
		}
	}

	if hasSocialLinks {
		if err := s.repo.txUpdateWithLinks(ctx, userID, input, slug); err != nil {
			return nil, err
		}
	} else {
		if err := s.repo.UpsertProfile(ctx, nil, userID, input); err != nil {
			return nil, err
		}
		if slug != "" {
			if err := s.repo.UpsertProfileSlug(ctx, userID, slug); err != nil {
				return nil, err
			}
		}
	}

	return s.GetMyProfile(ctx, userID)
}

func (s *Service) UploadAvatar(ctx context.Context, userID string, r io.Reader, size int64) (string, error) {
	if size > maxAvatarBytes {
		return "", fmt.Errorf("profile: avatar must be under 5 MB")
	}

	limited := io.LimitReader(r, maxAvatarBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("profile: read avatar bytes: %w", err)
	}
	if int64(len(data)) > maxAvatarBytes {
		return "", fmt.Errorf("profile: avatar must be under 5 MB")
	}

	detected := http.DetectContentType(data[:min(512, len(data))])
	if detected != "image/jpeg" && detected != "image/png" && detected != "image/webp" {
		return "", fmt.Errorf("profile: only JPEG, PNG, and WebP avatars are supported")
	}

	rndHex := authtoken.RandomHex(16)

	var uploadData []byte
	var uploadMime string
	var ext string
	if detected == "image/webp" {
		uploadData = data
		uploadMime = "image/webp"
		ext = ".webp"
	} else {
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return "", fmt.Errorf("profile: decode avatar image: %w", err)
		}

		squared := cropToSquare(img)
		resized := resizeNearest(squared, avatarOutputSize, avatarOutputSize)

		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 85}); err != nil {
			return "", fmt.Errorf("profile: encode avatar jpeg: %w", err)
		}
		uploadData = buf.Bytes()
		uploadMime = "image/jpeg"
		ext = ".jpg"
	}

	oldURL, err := s.repo.getOldAvatarURL(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("profile: read old avatar url: %w", err)
	}

	key := fmt.Sprintf("%s/%s/%s%s", avatarKeyPrefix, userID, rndHex, ext)

	publicURL, err := s.storage.Upload(ctx, key, uploadMime, bytes.NewReader(uploadData), int64(len(uploadData)))
	if err != nil {
		return "", fmt.Errorf("profile: upload avatar: %w", err)
	}

	if err := s.repo.UpdateAvatar(ctx, userID, publicURL); err != nil {
		if delErr := s.storage.Delete(ctx, key); delErr != nil {
			slog.Error("profile: delete orphaned avatar", "error", delErr, "key", key)
		}
		return "", fmt.Errorf("profile: save avatar url: %w", err)
	}

	if oldURL != "" {
		oldKey := extractMinioKey(oldURL)
		if oldKey != "" {
			if delErr := s.storage.Delete(ctx, oldKey); delErr != nil {
				slog.Error("profile: delete replaced avatar", "error", delErr, "key", oldKey)
			}
		}
	}

	return publicURL, nil
}

func (s *Service) DeleteAvatar(ctx context.Context, userID string) error {
	oldURL, err := s.repo.DeleteAvatar(ctx, userID)
	if err != nil {
		return fmt.Errorf("profile: delete avatar db: %w", err)
	}
	if oldURL == "" {
		return nil
	}
	key := extractMinioKey(oldURL)
	if key == "" {
		return nil
	}
	if err := s.storage.Delete(ctx, key); err != nil {
		return fmt.Errorf("profile: delete avatar storage: %w", err)
	}
	return nil
}

func (s *Service) AddSkill(ctx context.Context, userID string, input AddSkillInput) (*Skill, error) {
	input.SkillName = strings.TrimSpace(input.SkillName)
	if input.SkillName == "" {
		return nil, fmt.Errorf("profile: skill name is required")
	}
	if len(input.SkillName) > 100 {
		return nil, fmt.Errorf("profile: skill name must be 100 characters or fewer")
	}
	if !slices.Contains(ValidSkillLevels, input.SkillLevel) {
		return nil, fmt.Errorf("profile: skill level must be one of: %s", strings.Join(ValidSkillLevels, ", "))
	}

	skill, err := s.repo.AddSkill(ctx, userID, input)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, fmt.Errorf("profile: skill already added: %w", ErrConflict)
		}
		return nil, fmt.Errorf("profile: add skill: %w", err)
	}
	return skill, nil
}

func (s *Service) RemoveSkill(ctx context.Context, userID, skillID string) error {
	if err := s.repo.RemoveSkill(ctx, userID, skillID); err != nil {
		return fmt.Errorf("profile: remove skill: %w", err)
	}
	return nil
}

func (s *Service) GetMyOverview(ctx context.Context, orgID, userID string) (*ProfileOverview, error) {
	breakdown, attempting, err := s.repo.GetDifficultyBreakdown(ctx, orgID, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get overview difficulty: %w", err)
	}

	calendar, err := s.repo.GetSubmissionCalendar(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get overview calendar: %w", err)
	}

	recent, err := s.repo.GetRecentActivity(ctx, userID, 15)
	if err != nil {
		return nil, fmt.Errorf("profile: get overview recent activity: %w", err)
	}

	languageStats, err := s.repo.GetLanguageBreakdown(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get overview language breakdown: %w", err)
	}

	var solvedTotal int
	for _, d := range breakdown {
		solvedTotal += d.Solved
	}

	activeDays, maxStreak, totalSubmissions := calendarStreak(calendar)

	return &ProfileOverview{
		Difficulty:       breakdown,
		SolvedTotal:      solvedTotal,
		Attempting:       attempting,
		Calendar:         calendar,
		TotalSubmissions: totalSubmissions,
		ActiveDays:       activeDays,
		MaxStreak:        maxStreak,
		RecentActivity:   recent,
		LanguageStats:    languageStats,
	}, nil
}

func calendarStreak(calendar []CalendarDay) (activeDays, maxStreak, totalSubmissions int) {
	activeDays = len(calendar)

	var prevDate time.Time
	var currentStreak int
	for i, day := range calendar {
		totalSubmissions += day.Count

		d, err := time.Parse("2006-01-02", day.Date)
		if err != nil {
			continue
		}
		if i > 0 && !prevDate.IsZero() && d.Sub(prevDate) == 24*time.Hour {
			currentStreak++
		} else {
			currentStreak = 1
		}
		if currentStreak > maxStreak {
			maxStreak = currentStreak
		}
		prevDate = d
	}

	return activeDays, maxStreak, totalSubmissions
}

func (s *Service) GetPublicProfile(ctx context.Context, slug string) (*PublicProfile, error) {
	prof, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("profile: get by slug: %w", err)
	}
	if !prof.PublicEnabled {
		return nil, ErrNotFound
	}

	pub := &PublicProfile{
		Name:            prof.Name,
		DisplayName:     prof.DisplayName,
		AvatarURL:       prof.AvatarURL,
		Bio:             prof.Bio,
		ExperienceLevel: prof.ExperienceLevel,
		CurrentRole:     prof.CurrentRole,
	}

	if prof.ShowSkills {
		skills, err := s.repo.GetSkills(ctx, prof.UserID)
		if err != nil {
			return nil, fmt.Errorf("profile: get public skills: %w", err)
		}
		pub.Skills = skills
	}

	if prof.ShowActivity {
		stats, err := s.repo.GetStats(ctx, prof.UserID)
		if err != nil {
			return nil, fmt.Errorf("profile: get public stats: %w", err)
		}
		pub.Stats = stats
	}

	socialLinks, err := s.repo.GetSocialLinks(ctx, prof.UserID)
	if err != nil {
		return nil, fmt.Errorf("profile: get public social links: %w", err)
	}
	pub.SocialLinks = socialLinks

	certs, err := s.certsRepo.ListMyCertificates(ctx, prof.UserID)
	if err != nil {
		return nil, fmt.Errorf("profile: get public certificates: %w", err)
	}
	for _, c := range certs {
		pub.Certificates = append(pub.Certificates, PublicCertificate{
			CourseTitle: c.CourseTitle,
			IssuedAt:    c.IssuedAt,
			CertUUID:    c.CertUUID,
		})
	}

	return pub, nil
}

func (s *Service) GetUserProfile(ctx context.Context, requesterUserID string, canViewMembers bool, orgID, targetUserID string) (*Profile, error) {
	if requesterUserID == targetUserID {
		return s.GetMyProfile(ctx, targetUserID)
	}
	if canViewMembers {
		member, err := s.repo.IsActiveOrgMember(ctx, orgID, targetUserID)
		if err != nil {
			return nil, fmt.Errorf("profile: check target membership: %w", err)
		}
		if member {
			return s.GetMyProfile(ctx, targetUserID)
		}

		return nil, ErrNotFound
	}
	return nil, ErrForbidden
}

func computeCompletion(p *Profile) int {
	var score int

	if p.AvatarURL != nil && *p.AvatarURL != "" {
		score += 10
	}
	if p.Bio != nil && *p.Bio != "" {
		score += 10
	}
	skillCount := len(p.Skills)
	if skillCount >= 1 {
		score += 10
	}
	if skillCount >= 3 {
		score += 15
	}
	if p.LearningGoal != nil && *p.LearningGoal != "" {
		score += 25
	}
	if len(p.TopicsInterest) >= 1 {
		score += 20
	}
	if p.SocialLinks != nil && (p.SocialLinks.LinkedIn != nil || p.SocialLinks.GitHub != nil || p.SocialLinks.Portfolio != nil) {
		score += 10
	}

	if score > 100 {
		score = 100
	}
	return score
}

func (s *Service) generateSlug(ctx context.Context, displayName string) (string, error) {
	base := strings.ToLower(displayName)
	base = strings.ReplaceAll(base, " ", "-")
	base = slugNonAlphaNum.ReplaceAllString(base, "")
	base = slugMultiHyphen.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")

	if base == "" {
		rnd := authtoken.RandomHex(4)
		return "user-" + rnd, nil
	}

	taken, err := s.repo.SlugExists(ctx, base)
	if err != nil {
		return "", fmt.Errorf("profile: check slug: %w", err)
	}
	if !taken {
		return base, nil
	}

	for i := 2; i <= 10; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		taken, err := s.repo.SlugExists(ctx, candidate)
		if err != nil {
			return "", fmt.Errorf("profile: check slug: %w", err)
		}
		if !taken {
			return candidate, nil
		}
	}

	rnd := authtoken.RandomHex(4)
	return base + "-" + rnd, nil
}

func extractMinioKey(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 2)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}

func cropToSquare(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := w
	if h < side {
		side = h
	}
	if w == h {
		return src
	}

	offsetX := b.Min.X + (w-side)/2
	offsetY := b.Min.Y + (h-side)/2
	cropRect := image.Rect(offsetX, offsetY, offsetX+side, offsetY+side)

	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(dst, dst.Bounds(), src, cropRect.Min, draw.Src)
	return dst
}

func resizeNearest(src image.Image, dstW, dstH int) image.Image {
	srcBounds := src.Bounds()
	srcW := srcBounds.Max.X - srcBounds.Min.X
	srcH := srcBounds.Max.Y - srcBounds.Min.Y

	if srcW == dstW && srcH == dstH {
		dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
		draw.Draw(dst, dst.Bounds(), src, srcBounds.Min, draw.Src)
		return dst
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		srcY := srcBounds.Min.Y + (y*srcH)/dstH
		for x := 0; x < dstW; x++ {
			srcX := srcBounds.Min.X + (x*srcW)/dstW
			r, g, b, a := src.At(srcX, srcY).RGBA()
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: uint8(a >> 8),
			})
		}
	}
	return dst
}

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func invalidInput(msg string) error { return &ValidationError{Message: msg} }

func handleChanged(next, current *string) bool {
	if next == nil {
		return false
	}
	return current == nil || *current != *next
}

func trimmed(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	return &v
}

func normalizeProfileInput(input UpdateProfileInput) UpdateProfileInput {
	input.Name = trimmed(input.Name)
	input.DisplayName = trimmed(input.DisplayName)
	input.Bio = trimmed(input.Bio)
	input.CurrentRole = trimmed(input.CurrentRole)
	input.LinkedIn = trimmed(input.LinkedIn)
	input.GitHub = trimmed(input.GitHub)
	input.Portfolio = trimmed(input.Portfolio)
	return input
}

func validateProfileInput(input UpdateProfileInput, currentHandle *string) error {
	if input.Name != nil && *input.Name == "" {
		return invalidInput("Full name can't be blank.")
	}
	if input.Name != nil && len([]rune(*input.Name)) > maxNameLength {
		return invalidInput("Full name must be 100 characters or fewer.")
	}
	if handleChanged(input.DisplayName, currentHandle) && *input.DisplayName != "" && !handlePattern.MatchString(*input.DisplayName) {
		return invalidInput("Display name must be 3 to 30 letters, numbers, dots, dashes or underscores, with no spaces.")
	}
	if input.CurrentRole != nil && len([]rune(*input.CurrentRole)) > maxRoleLength {
		return invalidInput("Current role must be 100 characters or fewer.")
	}
	if input.LastPage != nil && !validLastPage(*input.LastPage) {
		return invalidInput(ErrInvalidLastPage.Error())
	}
	if input.ExperienceLevel != nil && !slices.Contains(ValidExperienceLevels, *input.ExperienceLevel) {
		return invalidInput(fmt.Sprintf("experience_level must be one of: %s", strings.Join(ValidExperienceLevels, ", ")))
	}
	if input.PreferredLearningStyle != nil && !slices.Contains(ValidLearningStyles, *input.PreferredLearningStyle) {
		return invalidInput(fmt.Sprintf("preferred_learning_style must be one of: %s", strings.Join(ValidLearningStyles, ", ")))
	}
	if input.YearsOfExperience != nil && (*input.YearsOfExperience < 0 || *input.YearsOfExperience > 50) {
		return invalidInput("years_of_experience must be between 0 and 50")
	}
	if input.Bio != nil && len(*input.Bio) > 500 {
		return invalidInput("bio must be 500 characters or fewer")
	}
	if input.WeeklyGoalHrs != nil && (*input.WeeklyGoalHrs < 1 || *input.WeeklyGoalHrs > 168) {
		return invalidInput("weekly_goal_hrs must be between 1 and 168")
	}
	if input.Timezone != nil {
		if _, err := time.LoadLocation(*input.Timezone); err != nil || *input.Timezone == "" {
			return invalidInput("timezone must be an IANA time zone such as Asia/Kolkata")
		}
	}
	if err := notifications.ValidatePrefs(input.Notifications); err != nil {
		return invalidInput(err.Error())
	}
	if input.Learning != nil {
		if err := input.Learning.Validate(); err != nil {
			return invalidInput("learning: " + err.Error())
		}
	}
	if input.DefaultLandingPage != nil && !slices.Contains(ValidDefaultLandingPages, *input.DefaultLandingPage) {
		return invalidInput(fmt.Sprintf("default_landing_page must be one of: %s", strings.Join(ValidDefaultLandingPages, ", ")))
	}
	if input.LinkedIn != nil {
		if err := validateHTTPSURL(*input.LinkedIn); err != nil {
			return invalidInput("LinkedIn " + err.Error())
		}
	}
	if input.GitHub != nil {
		if err := validateHTTPSURL(*input.GitHub); err != nil {
			return invalidInput("GitHub " + err.Error())
		}
	}
	if input.Portfolio != nil {
		if err := validateHTTPSURL(*input.Portfolio); err != nil {
			return invalidInput("Portfolio " + err.Error())
		}
	}
	return nil
}

func validateHTTPSURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return errors.New("must be a full web address starting with https:// or http://.")
	}
	return nil
}
