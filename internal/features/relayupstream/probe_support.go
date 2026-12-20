package relayupstream

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
)

// maxResponseBody caps what is read from one upstream response.
const maxResponseBody = 16 << 20

// Doer sends one HTTP request. *http.Client satisfies it.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// UpstreamError is a non-success answer from an upstream site.
type UpstreamError struct {
	Status  int
	Code    string
	Message string
}

func (e *UpstreamError) Error() string {
	parts := []string{}
	if e.Status != 0 {
		parts = append(parts, fmt.Sprintf("HTTP %d", e.Status))
	}
	if e.Code != "" {
		parts = append(parts, e.Code)
	}
	head := strings.Join(parts, " ")
	if e.Message == "" {
		return "上游拒绝：" + head
	}
	if head == "" {
		return "上游拒绝：" + e.Message
	}
	return "上游拒绝：" + head + "：" + e.Message
}

const htmlSnippetPrefix = "上游返回 HTML 错误页"

var htmlTitlePattern = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// snippet is a short, single-line view of a body for error messages. HTML
// error pages (e.g. nginx/Cloudflare 502) are summarized so raw markup is not
// stored or shown in logs.
func snippet(body []byte) string {
	text := strings.Join(strings.Fields(string(body)), " ")
	lower := strings.ToLower(text)
	if strings.Contains(lower, "<!doctype") || strings.Contains(lower, "<html") {
		if match := htmlTitlePattern.FindStringSubmatch(text); len(match) == 2 {
			title := strings.Join(strings.Fields(html.UnescapeString(match[1])), " ")
			if title != "" {
				if len([]rune(title)) > 120 {
					title = string([]rune(title)[:120]) + "…"
				}
				return htmlSnippetPrefix + "：" + title
			}
		}
		return htmlSnippetPrefix
	}
	if len([]rune(text)) > 160 {
		text = string([]rune(text)[:160]) + "…"
	}
	return text
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func randomKey() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// unsupportedModelError reports whether an upstream error payload is an
// explicit model-level rejection rather than a missing endpoint or outage.
func unsupportedModelError(errText string) bool {
	start := strings.IndexByte(errText, '{')
	if start < 0 {
		return false
	}
	var body struct {
		Code  json.RawMessage `json:"code"`
		Type  json.RawMessage `json:"type"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.NewDecoder(strings.NewReader(errText[start:])).Decode(&body); err != nil {
		return false
	}
	known := func(raw json.RawMessage) bool {
		var code string
		if json.Unmarshal(raw, &code) != nil {
			return false
		}
		switch strings.ToLower(strings.TrimSpace(code)) {
		case "model_not_found", "model_not_supported", "unsupported_model", "model_not_available":
			return true
		}
		return false
	}
	if known(body.Code) || known(body.Type) {
		return true
	}
	var nested struct {
		Code    json.RawMessage `json:"code"`
		Type    json.RawMessage `json:"type"`
		Status  string          `json:"status"`
		Message string          `json:"message"`
	}
	if json.Unmarshal(body.Error, &nested) != nil {
		return false
	}
	return known(nested.Code) || known(nested.Type) ||
		(nested.Status == "NOT_FOUND" && strings.Contains(nested.Message, "is not available for this group"))
}

// relayBalanceRefusalMarkers matches upstream balance/quota exhaustion replies
// returned by relay sites (kept stdlib-only so the standalone public probe
// shares the exact same list).
var relayBalanceRefusalMarkers = []string{
	"insufficient user balance",
	"insufficient account balance",
	"insufficient balance",
	"insufficient quota",
	"insufficient user quota",
	"insufficient_quota",
	"insufficient_user_quota",
	"insufficient_balance",
	"insufficient_account_balance",
	"api_key_quota_exhausted",
	"apikey_quota_exhausted",
	"quota_exhausted",
	"quota_exceeded",
	"balance_exhausted",
	"account_balance_exhausted",
	"billing_reject_backoff",
	"user balance is insufficient",
	"user's balance is insufficient",
	"user account balance is insufficient",
	"account balance is not enough",
	"user balance is not enough",
	"balance is not enough",
	"balance is insufficient",
	"balance exhausted",
	"account balance exhausted",
	"quota exhausted",
	"quota has been exceeded",
	"quota exceeded",
	"exceeded your current quota",
	"billing quota",
	"too many recent billing rejections",
	"please top up",
	"top up your",
	"top-up your",
	"payment required",
	"not enough quota to pre-consume",
	"预扣费额度失败",
	"余额不足",
	"额度不足",
	"余额已用完",
	"余额耗尽",
	"额度已用完",
	"额度耗尽",
	"配额不足",
	"配额已用完",
	"配额耗尽",
}

func probeBalanceRefusal(texts ...string) bool {
	for _, text := range texts {
		if strings.TrimSpace(text) == "" {
			continue
		}
		lower := strings.ToLower(text)
		for _, marker := range relayBalanceRefusalMarkers {
			if strings.Contains(lower, marker) {
				return true
			}
		}
	}
	return false
}
