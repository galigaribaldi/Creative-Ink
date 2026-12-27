//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>

// WebKit (TextCheckerMac.mm) reads "WebContinuousSpellCheckingEnabled" with
// boolForKey, so an app that never sets it gets NO: WKWebView then ignores
// spellcheck="true". Safari registers it; Wails does not. registerDefaults
// only fills the registration domain (not persisted), so a value the user
// chose (Edit > Spelling) still wins.
static void registerSpellingDefaults(void) {
	@autoreleasepool {
		[[NSUserDefaults standardUserDefaults] registerDefaults:@{
			@"WebContinuousSpellCheckingEnabled": @YES,
		}];
	}
}
*/
import "C"

// Before wails.Run creates the WKWebView. Every editable element of the UI
// that is not prose sets spellcheck="false"; the editor follows ui.spellcheck
// (Editor.svelte, off by default).
func init() { C.registerSpellingDefaults() }
