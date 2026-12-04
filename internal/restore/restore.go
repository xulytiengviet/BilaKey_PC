// Package restore uses the Chữ không dấu Studio unigram/bigram data locally.
// The Viterbi recurrence interpolates Underthesea's conditional and unigram
// probabilities. The caller owns the text and decides whether to apply a result.
package restore

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

//go:embed model.json.gz
var compressed []byte

type modelData struct {
	Format  int
	Words   []string
	Counts  []int
	Bigrams [][3]int
}
type Model struct {
	words         []string
	counts        []int
	ids           map[string]int
	variants      map[string][]int
	bigram        map[[2]int]int
	probabilities []float64
}

var Load = sync.OnceValues(func() (*Model, error) {
	gz, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	var d modelData
	if err = json.NewDecoder(gz).Decode(&d); err != nil {
		return nil, err
	}
	if d.Format != 1 || len(d.Words) != len(d.Counts) || len(d.Words) == 0 {
		return nil, fmt.Errorf("dữ liệu phục hồi dấu không hợp lệ")
	}
	m := &Model{words: d.Words, counts: d.Counts, ids: make(map[string]int, len(d.Words)), variants: map[string][]int{}, bigram: make(map[[2]int]int, len(d.Bigrams)), probabilities: make([]float64, len(d.Counts))}
	total := float64(len(d.Words))
	for i, w := range d.Words {
		m.ids[w] = i
		k := baseLetters(w)
		m.variants[k] = append(m.variants[k], i)
		total += float64(d.Counts[i])
	}
	for i, c := range d.Counts {
		m.probabilities[i] = float64(c+1) / total
	}
	for _, b := range d.Bigrams {
		m.bigram[[2]int{b[0], b[1]}] = b[2]
	}
	return m, nil
})

func baseLetters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		if r == 'đ' {
			return 'd'
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
}

var tokens = regexp.MustCompile(`(?i:https?://|www\.)[^\s<>]+|[\pL\pM0-9._%+\-]+@[\pL0-9.\-]+\.[\pL]{2,}|[\pL\pM0-9_]+(?:[./:@+\-][\pL\pM0-9_]+)*|[ \t]+|(?s:.)`)
var english = func() map[string]bool {
	m := map[string]bool{}
	for _, word := range strings.Fields("api github google windows linux javascript python typescript email browser server client search format test download upload file folder clipboard unicode http https json html css source code build debug function return import export microsoft excel word outlook powerpoint docker deepseek") {
		m[word] = true
	}
	return m
}()

func editable(s string) bool {
	if s == "" || utf8.RuneCountInString(s) > 24 || english[strings.ToLower(s)] {
		return false
	}
	for i, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			return false
		}
		if i > 0 && unicode.IsUpper(r) && s != strings.ToUpper(s) {
			return false
		}
	}
	return true
}
func letterCase(raw, word string) string {
	if raw == strings.ToUpper(raw) {
		return strings.ToUpper(word)
	}
	if raw[0] >= 'A' && raw[0] <= 'Z' {
		r, n := utf8.DecodeRuneInString(word)
		return string(unicode.ToUpper(r)) + word[n:]
	}
	return word
}
func (m *Model) score(prev, id int) float64 {
	if prev < 0 {
		return math.Log(m.probabilities[id])
	}
	conditional := float64(m.bigram[[2]int{prev, id}]) / float64(max(m.counts[prev], 1))
	return math.Log(.8*conditional + .2*m.probabilities[id])
}

// Next is bounded to the candidates of one syllable and has no I/O. The live
// IME commits only sufficiently separated predictions and retains the raw keys.
func (m *Model) Next(previous, raw string) string {
	if !editable(raw) {
		return raw
	}
	prev, ok := m.ids[strings.ToLower(previous)]
	if !ok {
		prev = -1
	}
	best, second, chosen := math.Inf(-1), math.Inf(-1), -1
	for _, id := range m.variants[strings.ToLower(raw)] {
		s := m.score(prev, id)
		if s > best {
			second, best, chosen = best, s, id
		} else if s > second {
			second = s
		}
	}
	if chosen < 0 || best-second < math.Log(2) {
		return raw
	}
	return letterCase(raw, m.words[chosen])
}

type Result struct {
	Text   string
	Review []string
}

type layer struct {
	at      int
	ids     []int
	scores  []float64
	parents []int
}

func (m *Model) Restore(input string) Result {
	parts := tokens.FindAllString(norm.NFC.String(input), -1)
	var chain []layer
	var review []string
	seen := make(map[string]bool)
	flag := func(s string) {
		if !seen[s] {
			review = append(review, s)
			seen[s] = true
		}
	}
	flush := func() {
		if len(chain) == 0 {
			return
		}
		last := chain[len(chain)-1]
		chosen := 0
		for j, s := range last.scores {
			if s > last.scores[chosen] {
				chosen = j
			}
		}
		suffix := make([]float64, len(last.ids))
		for i := len(chain) - 1; i >= 0; i-- {
			l := chain[i]
			raw := parts[l.at]
			if editable(raw) {
				best := l.scores[chosen] + suffix[chosen]
				for j, s := range l.scores {
					if j != chosen && best-(s+suffix[j]) < math.Log(2) {
						flag(raw)
						break
					}
				}
				parts[l.at] = letterCase(raw, m.words[l.ids[chosen]])
			}
			if i > 0 {
				prior := chain[i-1]
				next := make([]float64, len(prior.ids))
				for k, prev := range prior.ids {
					next[k] = math.Inf(-1)
					for j, id := range l.ids {
						next[k] = max(next[k], m.score(prev, id)+suffix[j])
					}
				}
				suffix = next
				chosen = l.parents[chosen]
			}
		}
		chain = chain[:0]
	}
	for i, raw := range parts {
		if raw[0] == ' ' || raw[0] == '\t' {
			continue
		}
		var ids []int
		if editable(raw) {
			ids = m.variants[strings.ToLower(raw)]
			if len(ids) == 0 {
				flag(raw)
			}
		} else if id, ok := m.ids[strings.ToLower(raw)]; ok && !english[strings.ToLower(raw)] && baseLetters(raw) != strings.ToLower(raw) {
			ids = []int{id}
		} else if _, numeric := m.ids["<num>"]; numeric && strings.Trim(raw, "0123456789") == "" {
			ids = []int{m.ids["<num>"]}
		}
		if len(ids) == 0 {
			flush()
			continue
		}
		l := layer{at: i, ids: ids, scores: make([]float64, len(ids)), parents: make([]int, len(ids))}
		for j, id := range ids {
			if len(chain) == 0 {
				l.scores[j] = m.score(-1, id)
				continue
			}
			prior := chain[len(chain)-1]
			l.scores[j] = math.Inf(-1)
			for k, prev := range prior.ids {
				s := prior.scores[k] + m.score(prev, id)
				if s > l.scores[j] {
					l.scores[j], l.parents[j] = s, k
				}
			}
		}
		chain = append(chain, l)
	}
	flush()
	return Result{Text: strings.Join(parts, ""), Review: review}
}
