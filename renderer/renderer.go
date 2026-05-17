package renderer

const ContentWidth = 80

func clampWidth(viewportWidth int) int {
	if viewportWidth <= 0 {
		return ContentWidth
	}
	return min(viewportWidth, ContentWidth)
}
