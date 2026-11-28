//go:build darwin && arm64

package translation_test

import (
	"fmt"

	"github.com/tmc/apple/swift/translation"
)

func ExampleNewTranslationSessionRequestSourceTextClientIdentifier() {
	id := "example"
	request, err := translation.NewTranslationSessionRequestSourceTextClientIdentifier("bonjour", &id)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer request.Close()
	text, err := request.SourceText()
	fmt.Println(text, err)
	// Output: bonjour <nil>
}
