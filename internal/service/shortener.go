package service

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"time"

	"shorter-url/internal/store"
)

var (
	ErrInvalidURL    = errors.New("invalid URL")
	ErrAliasExists   = errors.New("alias already exists")
	ErrLinkNotFound  = errors.New("link not found")
	ErrLinkExpired   = errors.New("link expired")
)

type ShortenerService struct {
	store *store.Store
}

func NewShortenerService(s *store.Store) *ShortenerService {
	return &ShortenerService{store: s}
}

func (s *ShortenerService) CreateShortLink(targetURL, alias string, expireAt *time.Time) (store.ShortenedURL, error) {
	if !isValidURL(targetURL) {
		return store.ShortenedURL{}, ErrInvalidURL
	}

	normalizedURL := normalizeURL(targetURL)

	if alias != "" {
		if _, ok := s.store.Get(alias); ok {
			return store.ShortenedURL{}, ErrAliasExists
		}
	} else {
		alias = generateShortCode(6)
		for _, ok := s.store.Get(alias); ok; _, ok = s.store.Get(alias) {
			alias = generateShortCode(6)
		}
	}

	shortenedURL := store.ShortenedURL{
		Code:       alias,
		Target:     normalizedURL,
		ExpireAt:   expireAt,
		HitsPerDay: make(map[string]int),
	}

	s.store.Create(shortenedURL)
	return shortenedURL, nil
}

func (s *ShortenerService) GetTargetURL(code string) (string, error) {
	url, ok := s.store.Get(code)
	if !ok {
		return "", ErrLinkNotFound
	}

	if url.ExpireAt != nil && time.Now().UTC().After(*url.ExpireAt) {
		s.store.Delete(code)
		return "", ErrLinkExpired
	}

	s.store.IncrementHits(code)
	return url.Target, nil
}

func (s *ShortenerService) GetStats(code string) (store.ShortenedURL, error) {
	url, ok := s.store.Get(code)
	if !ok {
		return store.ShortenedURL{}, ErrLinkNotFound
	}
	return url, nil
}

func (s *ShortenerService) DeleteLink(code string) error {
	if _, ok := s.store.Get(code); !ok {
		return ErrLinkNotFound
	}
	s.store.Delete(code)
	return nil
}

func isValidURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func normalizeURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL // Should not happen if isValidURL is called before
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	return u.String()
}

func generateShortCode(length int) string {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		panic(err) // Should not happen
	}
	return base64.URLEncoding.EncodeToString(b)
}
