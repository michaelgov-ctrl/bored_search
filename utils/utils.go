package utils

import (
	"iter"
)

// everybodies favorite package

/*
// not used after restructuring
func NewRespHTML(isNewSearch bool, resBuf, moreBuf *bytes.Buffer) []byte {
	if isNewSearch {
		return fmt.Appendf([]byte{}, `
                <div id="results" hx-swap-oob="innerHTML">%s</div>
                <form id="more" hx-swap-oob="outerHTML">%s</form>
            `, resBuf.Bytes(), moreBuf.Bytes())
	}

	return fmt.Appendf([]byte{}, `
			<div id="results" hx-swap-oob="beforeend">%s</div>
			<form id="more" hx-swap-oob="outerHTML">%s</form>
		`, resBuf.Bytes(), moreBuf.Bytes())
}

func BufferMoreHTML(more bool, skip int) string {
	if more {
		return fmt.Sprintf(`
			<form id="more" ws-send hx-trigger="revealed once" hx-swap="outerHTML" hx-target="#more" hx-vals='{"skip": "%d"}'>
				<div class='indicator'>Loading more...</div>
			</form>
		`, skip)
	}

	return "<div id=\"more\"></div>"
}

func BufferResultsHTML(key string) string {
	return fmt.Sprintf("<div class='item'>%s</div>", key)
}
*/

func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		var i int
		for v := range seq {
			if i >= n {
				return
			}
			i++

			if !yield(v) {
				return
			}
		}
	}
}
