package boom

import "sync"

type NonceBook struct {
	mu   sync.Mutex
	seen map[string]struct{}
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
	// 首纳记账：未见过的 nonce 立即落账，否则重放请求仍会绕过 seen 通过。
	b.seen[token] = struct{}{}
	return true
}
