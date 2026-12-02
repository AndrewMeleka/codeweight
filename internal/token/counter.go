// Package token counts LLM tokens in text.
package token

import (
	"sync"
	"unicode/utf8"

	"github.com/pkoukk/tiktoken-go"
	tiktokenloader "github.com/pkoukk/tiktoken-go-loader"
)

// Encoding is the tokenizer encoding used by the default counter.
const Encoding = "o200k_base"

// Counter counts tokens in a piece of text.
type Counter interface {
	Count(text []byte) int
	// Name identifies the tokenizer; it is part of the cache key.
	Name() string
}

// Estimate is a fallback counter: roughly 4 characters per token.
type Estimate struct{}

// Count returns ceil(runes/4).
func (Estimate) Count(text []byte) int { return (utf8.RuneCount(text) + 3) / 4 }

// Name implements Counter.
func (Estimate) Name() string { return "estimate-chars/4" }

type tiktokenCounter struct{ enc *tiktoken.Tiktoken }

func (t tiktokenCounter) Count(text []byte) int {
	if len(text) == 0 {
		return 0
	}
	return len(t.enc.EncodeOrdinary(string(text)))
}

func (tiktokenCounter) Name() string { return Encoding }

var (
	once    sync.Once
	def     Counter
	initErr error
)

// Default returns the o200k_base counter, loaded from embedded data (no network).
// If the encoding cannot be loaded it falls back to Estimate and returns the error.
func Default() (Counter, error) {
	once.Do(func() {
		tiktoken.SetBpeLoader(tiktokenloader.NewOfflineLoader())
		enc, err := tiktoken.GetEncoding(Encoding)
		if err != nil {
			def, initErr = Estimate{}, err
			return
		}
		def = tiktokenCounter{enc: enc}
	})
	return def, initErr
}
