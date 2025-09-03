package service

import (
	"context"
	"errors"
	"net"
	"time"

	"ganapatih-url-shortener-backend/internal/models"
	"ganapatih-url-shortener-backend/internal/repository"
	"ganapatih-url-shortener-backend/internal/util"
)

type URLService interface {
	Shorten(ctx context.Context, rawURL string) (token, shortURL string, err error)
	ResolveAndTrack(ctx context.Context, token, userAgent, referrer, ip string) (longURL string, err error)
	Stats(ctx context.Context, token string) (*StatsResponse, error)
}

type urlService struct {
	repo   repository.URLRepository
	base   string
	ipSalt string
}

type StatsResponse struct {
	Token       string    `json:"token"`
	LongURL     string    `json:"longUrl"`
	HitCount    int64     `json:"hitCount"`
	LastClicked time.Time `json:"lastClickedAt,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

func NewURLService(repo repository.URLRepository, baseURL, ipSalt string) URLService {
	return &urlService{repo: repo, base: baseURL, ipSalt: ipSalt}
}

func (s *urlService) Shorten(ctx context.Context, rawURL string) (string, string, error) {
	norm, err := util.NormalizeURL(rawURL)
	if err != nil {
		return "", "", err
	}

	h := util.SHA256(norm)
	if m, err := s.repo.GetByHash(ctx, h); err == nil {
		return m.Token, util.MakeShortURL(s.base, m.Token), nil
	}

	// Generate unique token with small retries on rare collision
	var token string
	for i := 0; i < 5; i++ {
		token = util.GenerateTokenBase62(8)
		m := &models.URLMapping{Token: token, LongURL: norm, URLHash: h}
		if err := s.repo.Create(ctx, m); err != nil {
			// Likely unique-constraint conflict, retry
			continue
		}
		return token, util.MakeShortURL(s.base, token), nil
	}
	return "", "", errors.New("failed to generate unique token")
}

func (s *urlService) ResolveAndTrack(ctx context.Context, token, userAgent, referrer, ip string) (string, error) {
	m, err := s.repo.GetByToken(ctx, token)
	if err != nil {
		return "", err
	}

	ipAddr := net.ParseIP(ip)
	ipHash := util.SHA256WithSalt(util.NormalizeIP(ipAddr), s.ipSalt)
	_ = s.repo.CreateClick(ctx, &models.URLClick{
		MappingID: m.ID,
		UserAgent: userAgent,
		Referrer:  referrer,
		IPHash:    ipHash,
	})
	return m.LongURL, nil
}

func (s *urlService) Stats(ctx context.Context, token string) (*StatsResponse, error) {
	m, err := s.repo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	count, last, err := s.repo.CountClicks(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return &StatsResponse{
		Token:       m.Token,
		LongURL:     m.LongURL,
		HitCount:    count,
		LastClicked: last,
		CreatedAt:   m.CreatedAt,
	}, nil
}
