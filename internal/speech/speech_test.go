package speech

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fakeBackend struct {
	mu       sync.Mutex
	started  bool
	stopped  bool
	canceled bool
	locale   string
	terms    []string
	snap     Snapshot
}

func (f *fakeBackend) Start(locale string, terms []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = true
	f.stopped = false
	f.canceled = false
	f.locale = locale
	f.terms = append([]string(nil), terms...)
	f.snap = Snapshot{Active: true, Level: 0.55, Text: "比特币"}
	return nil
}

func (f *fakeBackend) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = true
	f.snap = Snapshot{Active: false, Done: true, Text: "比特币最近为什么下跌"}
}

func (f *fakeBackend) Cancel() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.canceled = true
	f.snap = Snapshot{Active: false, Done: true}
}

func (f *fakeBackend) Poll() (Snapshot, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.snap, true
}

func TestRecognizerStreamingLifecycleAndJoinDraft(t *testing.T) {
	if got := JoinDraft("", "你好"); got != "你好" {
		t.Fatalf("expected 你好, got %q", got)
	}
	if got := JoinDraft("帮我分析", "纳指回调"); got != "帮我分析纳指回调" {
		t.Fatalf("expected CJK join without extra space, got %q", got)
	}
	if got := JoinDraft("analyze", "BTC"); got != "analyze BTC" {
		t.Fatalf("expected ASCII space join, got %q", got)
	}

	fb := &fakeBackend{}
	var mu sync.Mutex
	var lastText string
	var lastLevel float32
	doneCh := make(chan string, 1)

	rec := NewRecognizerWithBackend(
		fb,
		func(_ int, lvl float32) {
			mu.Lock()
			lastLevel = lvl
			mu.Unlock()
		},
		func(text string, final bool) {
			mu.Lock()
			lastText = text
			mu.Unlock()
			if final {
				select {
				case doneCh <- text:
				default:
				}
			}
		},
		nil,
	)

	if !rec.NativeAvailable() {
		t.Fatalf("expected NativeAvailable=true with backend")
	}

	active := rec.Toggle(StartOptions{Locale: "zh-CN", ContextTerms: []string{"BTC", "纳指"}})
	if !active {
		t.Fatalf("expected first Toggle to start recording")
	}

	// Wait briefly for partial streaming text & live level
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		txt, lvl := lastText, lastLevel
		mu.Unlock()
		if txt == "比特币" && lvl > 0.5 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	mu.Lock()
	if lastText != "比特币" || lastLevel < 0.5 {
		mu.Unlock()
		t.Fatalf("expected partial text '比特币' and level > 0.5, got text=%q level=%.2f", lastText, lastLevel)
	}
	mu.Unlock()

	// Second click toggles stop and flushes final transcript
	if rec.Toggle(StartOptions{}) {
		t.Fatalf("expected second Toggle to return active=false")
	}
	select {
	case final := <-doneCh:
		if final != "比特币最近为什么下跌" {
			t.Fatalf("expected final transcript, got %q", final)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for final transcript flush")
	}
}

func TestOpenCompiledDarwinDylibIfPresent(t *testing.T) {
	dylib := filepath.Join("..", "..", "build", "bin", "libPortfolixSpeech.dylib")
	if _, err := os.Stat(dylib); err != nil {
		t.Skip("libPortfolixSpeech.dylib not built yet")
	}
	b, err := openDarwinDylib(dylib)
	if err != nil {
		t.Fatalf("openDarwinDylib(%s) failed: %v", dylib, err)
	}
	if b == nil {
		t.Skip("non-darwin platform")
	}
	snap, ok := b.Poll()
	if !ok {
		t.Fatalf("expected initial Poll() from libPortfolixSpeech.dylib to succeed")
	}
	if snap.Active || !snap.Done {
		t.Fatalf("expected idle initial snapshot (active=false, done=true), got %+v", snap)
	}
}
