package pad

import "strings"

// PadRight 右侧补 pad 字符直到长度 width。原串已超长则原样返回。
func PadRight(s string, pad rune, width int) string {
	gap := width - displayLen(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(string(pad), gap)
}

// PadLeft 左侧补。
func PadLeft(s string, pad rune, width int) string {
	gap := width - displayLen(s)
	if gap <= 0 {
		return s
	}
	return strings.Repeat(string(pad), gap) + s
}

// PadCenter 居中，左右尽量均分，多出来的一个补右边。
func PadCenter(s string, pad rune, width int) string {
	gap := width - displayLen(s)
	if gap <= 0 {
		return s
	}
	left := gap / 2
	right := gap - left
	return strings.Repeat(string(pad), left) + s + strings.Repeat(string(pad), right)
}

// displayLen 按字符数计（中文等宽字符算 1），足够应付大多数对齐场景。
func displayLen(s string) int {
	return len([]rune(s))
}
