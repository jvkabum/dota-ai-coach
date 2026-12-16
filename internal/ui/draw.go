package ui

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// renderAdviceLayer draws the top panel with the AI advice, dynamically sized to its content.
func (o *Overlay) renderAdviceLayer() {
	padding := float32(12)
	titleSize := float32(15)
	textSize := int32(17)
	maxWidth := int32(o.adviceRect.Width - padding*2)

	textH := o.measureWrappedTextHeight(o.aiAdvice, maxWidth, textSize)
	dynamicH := padding + titleSize + 10 + float32(textH) + padding
	if dynamicH < 64 {
		dynamicH = 64
	}
	if dynamicH > o.adviceRect.Height {
		dynamicH = o.adviceRect.Height
	}

	rect := rl.Rectangle{
		X:      o.adviceRect.X,
		Y:      o.adviceRect.Y,
		Width:  o.adviceRect.Width,
		Height: dynamicH,
	}

	rl.DrawRectangleRounded(rect, 0.06, 8, rl.NewColor(12, 16, 24, 235))
	rl.DrawRectangleRoundedLinesEx(rect, 0.06, 8, 2, rl.NewColor(212, 175, 55, 220))

	rl.DrawTextEx(o.font, "ESTRATEGISTA IA  [F9/F10]", rl.Vector2{X: rect.X + padding, Y: rect.Y + padding}, titleSize, 1, rl.NewColor(212, 175, 55, 240))

	textY := int32(rect.Y + padding + titleSize + 10)
	o.drawWrappedText(o.aiAdvice, int32(rect.X+padding), textY, maxWidth, textSize, rl.NewColor(240, 244, 248, 255))
}

func (o *Overlay) measureWrappedTextHeight(text string, maxWidth, fontSize int32) int32 {
	if text == "" {
		return fontSize + 6
	}
	lines := int32(1)
	spaceW := rl.MeasureTextEx(o.font, " ", float32(fontSize), 1).X
	lineW := float32(0)
	word := ""
	flushWord := func(w string) {
		if w == "" {
			return
		}
		ww := rl.MeasureTextEx(o.font, w, float32(fontSize), 1).X
		if lineW > 0 && lineW+spaceW+ww > float32(maxWidth) {
			lines++
			lineW = ww
		} else if lineW > 0 {
			lineW += spaceW + ww
		} else {
			lineW = ww
		}
	}
	for _, r := range text {
		if r == '\n' {
			flushWord(word)
			word = ""
			lines++
			lineW = 0
		} else if r == ' ' {
			flushWord(word)
			word = ""
		} else {
			word += string(r)
		}
	}
	flushWord(word)
	return lines * (fontSize + 6)
}

// renderInputLayer draws the bottom panel for question input.
func (o *Overlay) renderInputLayer() {
	borderColor := rl.NewColor(70, 82, 105, 230)
	if o.GetActiveField() == FieldPrompt {
		borderColor = rl.NewColor(80, 220, 120, 255)
	}

	rl.DrawRectangleRounded(o.textBoxRect, 0.08, 8, rl.NewColor(12, 16, 24, 235))
	rl.DrawRectangleRoundedLinesEx(o.textBoxRect, 0.08, 8, 2, borderColor)

	padding := float32(12)

	headerSize := float32(13)
	rl.DrawTextEx(o.font, "SUA PERGUNTA:", rl.Vector2{X: o.textBoxRect.X + padding, Y: o.textBoxRect.Y + padding}, headerSize, 1, rl.NewColor(150, 165, 185, 255))

	displayText := o.promptText
	if o.GetActiveField() == FieldPrompt {
		o.cursorCounter++
		if (o.cursorCounter/30)%2 == 0 {
			displayText += "|"
		}
	}

	textY := int32(o.textBoxRect.Y + padding + headerSize + 5)
	textSize := int32(16)

	color := rl.White
	if o.promptText == "" && o.GetActiveField() != FieldPrompt {
		displayText = "Clique ou aperte F10 para perguntar..."
		color = rl.NewColor(120, 130, 145, 255)
	}

	o.drawWrappedText(displayText, int32(o.textBoxRect.X+padding), textY, int32(o.textBoxRect.Width-padding*2), textSize, color)
}

// renderContextLayer draws the right panel for game context input.
func (o *Overlay) renderContextLayer() {
	borderColor := rl.NewColor(70, 82, 105, 230)
	if o.GetActiveField() == FieldContext {
		borderColor = rl.NewColor(80, 220, 120, 255)
	}

	rl.DrawRectangleRounded(o.contextRect, 0.08, 8, rl.NewColor(12, 16, 24, 235))
	rl.DrawRectangleRoundedLinesEx(o.contextRect, 0.08, 8, 2, borderColor)

	padding := float32(12)

	headerSize := float32(14)
	rl.DrawTextEx(o.font, "CONTEXTO:", rl.Vector2{X: o.contextRect.X + padding, Y: o.contextRect.Y + padding}, headerSize, 1, rl.SkyBlue)

	text := o.gameContext
	if text == "" && o.GetActiveField() != FieldContext {
		text = "Itens inimigos, funções, etc..."
	}

	o.drawWrappedText(text, int32(o.contextRect.X+padding), int32(o.contextRect.Y+30), int32(o.contextRect.Width-padding*2), 14, rl.LightGray)
}

// drawWrappedText draws text with word wrapping.
func (o *Overlay) drawWrappedText(text string, x, y, maxWidth, fontSize int32, color rl.Color) {
	if text == "" {
		return
	}

	runes := []rune(text)
	var currentLine string
	currentY := float32(y)
	lineHeight := float32(fontSize + 4)
	spacing := float32(1)

	for i := 0; i < len(runes); i++ {
		char := string(runes[i])

		if char == "\n" {
			rl.DrawTextEx(o.font, currentLine, rl.Vector2{X: float32(x), Y: currentY}, float32(fontSize), spacing, color)
			currentLine = ""
			currentY += lineHeight
			continue
		}

		testLine := currentLine + char
		textSize := rl.MeasureTextEx(o.font, testLine, float32(fontSize), spacing)

		if int32(textSize.X) > maxWidth {
			rl.DrawTextEx(o.font, currentLine, rl.Vector2{X: float32(x), Y: currentY}, float32(fontSize), spacing, color)
			currentY += lineHeight
			currentLine = char
		} else {
			currentLine = testLine
		}
	}
	rl.DrawTextEx(o.font, currentLine, rl.Vector2{X: float32(x), Y: currentY}, float32(fontSize), spacing, color)
}
