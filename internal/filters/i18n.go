package filters

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/tns/go-foaas/internal/renderers"
)

const (
	i18nName        = "i18n"
	i18nPriority    = 2
	i18nCacheSize   = 4096
	i18nSeparator   = "␤"
	i18nDefaultLang = "en"
	translateURL    = "https://api.mymemory.translated.net/get"
	translateTimeout = 5 * time.Second
)

// translationCache is a tiny LRU: we keep insertion order in a slice so the
// oldest key can be evicted in O(1) when we exceed CACHE_SIZE. Protected by a
// mutex because gin requests run concurrently.
type translationCache struct {
	mu      sync.Mutex
	entries map[string]string
	order   []string
	maxSize int
}

func newTranslationCache(maxSize int) *translationCache {
	return &translationCache{
		entries: make(map[string]string),
		order:   make([]string, 0, maxSize),
		maxSize: maxSize,
	}
}

func (c *translationCache) get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.entries[key]
	return v, ok
}

func (c *translationCache) put(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = value
	for len(c.order) > c.maxSize {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
}

type translationResponse struct {
	ResponseData struct {
		TranslatedText string `json:"translatedText"`
	} `json:"responseData"`
}

func newI18nFilter(logger *logrus.Logger) *Filter {
	cache := newTranslationCache(i18nCacheSize)
	client := &http.Client{Timeout: translateTimeout}

	return &Filter{
		Name:     i18nName,
		Priority: i18nPriority,

		Applies: func(c *gin.Context) bool {
			_, ok := c.GetQuery("i18n")
			return ok
		},

		Process: func(c *gin.Context, data *renderers.Data, next NextFn) {
			lang := strings.TrimSpace(c.Query("i18n"))
			if lang == "" {
				lang = detectLang(c)
			}
			if lang == "" {
				lang = i18nDefaultLang
			}

			// Shortcut when source == target; mymemory would 400 on en|en anyway.
			if lang == i18nDefaultLang {
				next(c, data)
				return
			}

			key := cacheKey(lang, data.Message, data.Subtitle)
			if cached, ok := cache.get(key); ok {
				if msg, sub, ok := splitPair(cached); ok {
					data.Message = msg
					data.Subtitle = sub
				}
				next(c, data)
				return
			}

			translated, err := translate(c.Request.Context(), client, lang, data.Message, data.Subtitle)
			if err != nil {
				logger.WithError(err).WithFields(logrus.Fields{
					"lang": lang,
					"path": c.Request.URL.Path,
				}).Warn("Failed to translate response via mymemory for FOAAS.")
				sendUpstreamError(c)
				return
			}

			if msg, sub, ok := splitPair(translated); ok {
				data.Message = msg
				data.Subtitle = sub
			}
			cache.put(key, translated)
			next(c, data)
		},
	}
}

// detectLang mimics i18next's Accept-Language sniffing: we take the first tag
// from the header (before any quality weights) and drop the region suffix so
// "fr-FR,fr;q=0.9" becomes "fr".
func detectLang(c *gin.Context) string {
	raw := c.GetHeader("Accept-Language")
	if raw == "" {
		return ""
	}
	first := strings.SplitN(raw, ",", 2)[0]
	first = strings.SplitN(first, ";", 2)[0]
	first = strings.TrimSpace(first)
	if dash := strings.Index(first, "-"); dash > 0 {
		first = first[:dash]
	}
	return strings.ToLower(first)
}

func cacheKey(lang, message, subtitle string) string {
	h := md5.Sum([]byte(lang + message + subtitle))
	return hex.EncodeToString(h[:])
}

// splitPair unpacks the "message ␤ subtitle" payload we send to mymemory.
// Translations occasionally come back with whitespace variance around the
// separator, so we trim after splitting.
func splitPair(joined string) (string, string, bool) {
	parts := strings.SplitN(joined, i18nSeparator, 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), true
}

func translate(ctx context.Context, client *http.Client, lang, message, subtitle string) (string, error) {
	q := fmt.Sprintf("%s %s %s", message, i18nSeparator, subtitle)

	params := url.Values{}
	params.Set("q", q)
	params.Set("langpair", fmt.Sprintf("en|%s", lang))

	fullURL := fmt.Sprintf("%s?%s", translateURL, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to build mymemory translate request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach mymemory translate endpoint: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read mymemory translate response body: %w", err)
	}

	var parsed translationResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("failed to decode mymemory translate response: %w", err)
	}
	if parsed.ResponseData.TranslatedText == "" {
		return "", fmt.Errorf("mymemory returned empty translation for lang=%s", lang)
	}
	return parsed.ResponseData.TranslatedText, nil
}

func sendUpstreamError(c *gin.Context) {
	c.String(http.StatusRequestTimeout, "408 Bad Gateway - Upstream api.mymemory.translated.net unavailable or returned bad data.")
}
