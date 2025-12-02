package store

import (
	"sync"
	"time"
)

type ShortenedURL struct {
	Code         string
	Target       string
	HitsTotal    int
	LastAccessAt *time.Time
	ExpireAt     *time.Time
	HitsPerDay   map[string]int
}

type Store struct {
	mu   sync.RWMutex
	urls map[string]ShortenedURL
}

func New() *Store {
	return &Store{
		urls: make(map[string]ShortenedURL),
	}
}

func (s *Store) Create(url ShortenedURL) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[url.Code] = url
}

func (s *Store) Get(code string) (ShortenedURL, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.urls[code]
	return url, ok
}

func (s *Store) Delete(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.urls, code)
}

func (s *Store) IncrementHits(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if url, ok := s.urls[code]; ok {
		now := time.Now().UTC()
		url.HitsTotal++
		url.LastAccessAt = &now
		day := now.Format("2006-01-02")
		if url.HitsPerDay == nil {
			url.HitsPerDay = make(map[string]int)
		}
		url.HitsPerDay[day]++
		s.urls[code] = url
	}
}
