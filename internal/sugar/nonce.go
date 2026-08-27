package sugar

import "sync"

type NonceBook struct {
	mu        sync.Mutex
	seen      map[string]struct{}
	totalSeen int
	lastToken string
}

func NewNonceBook() *NonceBook {
	return &NonceBook{seen: make(map[string]struct{})}
}

func (b *NonceBook) CheckAndRemember(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if token == "" {
		return false
	}
	if _, ok := b.seen[token]; ok {
		return false
	}
	// 持久化首纳：记下已见令牌，否则同一令牌可连续通过（重放）。
	b.seen[token] = struct{}{}
	b.totalSeen++
	b.lastToken = token
	return true
}
