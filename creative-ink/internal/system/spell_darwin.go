//go:build darwin

package system

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>
#include <string.h>

static char *spellLanguages(void) {
 @autoreleasepool {
  NSArray *languages = [[NSSpellChecker sharedSpellChecker] availableLanguages];
  return strdup(([[languages componentsJoinedByString:@"\n"] UTF8String] ?: ""));
 }
}

// NULL means correct. An empty string means misspelled without suggestions.
static char *spellWord(const char *word, const char *lang) {
 @autoreleasepool {
  NSSpellChecker *checker = [NSSpellChecker sharedSpellChecker];
  NSString *text = [NSString stringWithUTF8String:word];
  NSString *language = lang ? [NSString stringWithUTF8String:lang] : nil;
  NSRange range = [checker checkSpellingOfString:text startingAt:0 language:language wrap:NO inSpellDocumentWithTag:0 wordCount:NULL];
  if (!range.length || range.location == NSNotFound) return NULL;
  NSArray *guesses = [checker guessesForWordRange:range inString:text language:language inSpellDocumentWithTag:0];
  NSArray *first = [guesses subarrayWithRange:NSMakeRange(0, MIN(5, guesses.count))];
  return strdup(([[first componentsJoinedByString:@"\n"] UTF8String] ?: ""));
 }
}
*/
import "C"
import (
	"context"
	"fmt"
	"strings"
	"sync"
	"unsafe"

	"creative-ink/internal/core"
)

var spellMu sync.Mutex

func takeSpellList(list *C.char) []string {
	defer C.free(unsafe.Pointer(list))
	s := C.GoString(list)
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func SpellLanguages() []string {
	spellMu.Lock()
	defer spellMu.Unlock()
	return takeSpellList(C.spellLanguages())
}

func CheckWords(ctx context.Context, lang string, words []string) (map[string][]string, error) {
	spellMu.Lock()
	defer spellMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var language *C.char
	if lang != "" {
		available := takeSpellList(C.spellLanguages())
		normalized := strings.ReplaceAll(lang, "-", "_")
		base, _, _ := strings.Cut(normalized, "_")
		for _, want := range []string{lang, normalized, base} {
			for _, have := range available {
				if strings.EqualFold(want, have) {
					language = C.CString(have)
					break
				}
			}
			if language != nil {
				break
			}
		}
		if language == nil {
			return nil, fmt.Errorf("%w: %s", core.ErrSpellLanguage, lang)
		}
		defer C.free(unsafe.Pointer(language))
	}
	bad := map[string][]string{}
	for _, word := range words {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		w := C.CString(word)
		guesses := C.spellWord(w, language)
		C.free(unsafe.Pointer(w))
		if guesses != nil {
			bad[word] = takeSpellList(guesses)
		}
	}
	return bad, ctx.Err()
}
