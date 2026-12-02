// Package prompts turns what a person asked for into what is sent to a
// provider, so images and videos follow the brand's look.
package prompts

import (
	"strings"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// Compose returns the prompt sent to the provider for a job of kind. Images
// and videos get the brand's name, short description and colors after the
// person's prompt. A voice job's prompt is the text to read, so it is sent
// as it is. A subtitle job's prompt guides the transcription's spelling, so
// it is the brand's name followed by the words the person gave.
func Compose(kind, prompt string, brand *models.Brand) string {
	prompt = strings.TrimSpace(prompt)
	if kind == models.KindSubtitles {
		name := ""
		if brand != nil {
			name = oneLine(brand.Name)
		}
		switch {
		case name == "":
			return oneLine(prompt)
		case prompt == "":
			return name + "."
		}
		return name + ". " + oneLine(prompt)
	}
	if kind == models.KindVoice || brand == nil {
		return prompt
	}
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString("\n\nThis is for the brand ")
	b.WriteString(quote(brand.Name))
	b.WriteString(".")
	if d := oneLine(brand.ShortDescription); d != "" {
		b.WriteString(" About the brand: ")
		b.WriteString(d)
		if !strings.HasSuffix(d, ".") {
			b.WriteString(".")
		}
	}
	if len(brand.Colors) > 0 {
		b.WriteString("\nBrand colors: ")
		for i, c := range brand.Colors {
			if i > 0 {
				b.WriteString(", ")
			}
			if name := oneLine(c.Name); name != "" {
				b.WriteString(name)
				b.WriteString(" ")
			}
			b.WriteString(strings.ToUpper(c.Hex))
		}
		b.WriteString(".")
		b.WriteString("\nFollow the brand's look and use these colors where they fit.")
	} else {
		b.WriteString("\nFollow the brand's look.")
	}
	return b.String()
}

// oneLine folds line breaks and runs of spaces, so a description cannot
// break the layout of the prompt.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func quote(s string) string {
	return "“" + oneLine(s) + "”"
}
