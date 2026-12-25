package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// findHit 是一处匹配：源文本里的字节范围，以及它所在的块。
type findHit struct {
	start, end int
	block      int
}

// finder 缓存解析结果，避免每敲一个字就重新解析整篇文稿。
type finder struct {
	src     string
	lower   string
	offsets []int // lower 与 src 字节宽度不同时的边界映射；nil 表示逐字节对齐
	doc     *parser.Document
	top     []int // 顶层块索引，按文档顺序，用于二分定位
}

// load 在文稿变化时重新解析。返回是否重建过。
func (f *finder) load(src string) bool {
	if f.doc != nil && f.src == src {
		return false
	}
	f.src = src
	f.doc = parser.Parse(src)
	f.lower, f.offsets = foldSource(src)
	f.top = f.top[:0]
	for i := range f.doc.Children(0) {
		f.top = append(f.top, i)
	}
	return true
}

// foldSource 返回小写文本；小写改变某个 rune 的 UTF-8 字节宽度时，
// 同时返回 lower 每个字节边界到 src 字节偏移的映射表（长度 len(lower)+1）。
func foldSource(src string) (string, []int) {
	lower := strings.ToLower(src)
	aligned := true
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRuneInString(src[i:])
		if utf8.RuneLen(unicode.ToLower(r)) != size {
			aligned = false
			break
		}
		i += size
	}
	if aligned {
		return lower, nil
	}
	var b strings.Builder
	b.Grow(len(src))
	offsets := make([]int, 0, len(src)+1)
	offsets = append(offsets, 0)
	for i := 0; i < len(src); {
		r, size := utf8.DecodeRuneInString(src[i:])
		lr := unicode.ToLower(r)
		b.WriteRune(lr)
		for k, n := 0, utf8.RuneLen(lr); k < n; k++ {
			offsets = append(offsets, i+size)
		}
		i += size
	}
	return b.String(), offsets
}

// find 返回不区分大小写的全部匹配。空查询返回 nil。
func (f *finder) find(query string) []findHit {
	if query == "" || f.doc == nil {
		return nil
	}
	q := strings.ToLower(query)
	if q == "" {
		return nil
	}
	var hits []findHit
	for off := 0; off < len(f.lower); {
		i := strings.Index(f.lower[off:], q)
		if i < 0 {
			break
		}
		lo := off + i
		le := lo + len(q)
		start, end := lo, le
		if f.offsets != nil {
			start, end = f.offsets[lo], f.offsets[le]
		}
		hits = append(hits, findHit{start: start, end: end, block: f.blockAt(start)})
		off = le
	}
	return hits
}

// blockAt 返回包含该字节偏移的顶层块索引；块 0 是文档根节点，不是可定位的块。
// 顶层块按 Start 递增，二分查找第一个 Start > off 的块，再检查其前一块是否覆盖。
func (f *finder) blockAt(off int) int {
	n := len(f.top)
	if n == 0 {
		return -1
	}
	k := sort.Search(n, func(i int) bool {
		return f.doc.Block(f.top[i]).Start > off
	})
	if k > 0 {
		i := f.top[k-1]
		b := f.doc.Block(i)
		if off >= b.Start && off < b.End {
			return i
		}
	}
	if k < n {
		return f.top[k]
	}
	return f.top[n-1]
}

// search 在当前文稿里查找，更新匹配列表；查询或文稿变化时把当前匹配复位。
func (a *app) search() {
	rebuild := a.finder.load(a.src)
	if rebuild || a.query != a.lastQuery {
		if rebuild {
			a.highlightKey = markKey{}
		}
		a.lastQuery = a.query
		a.matches = a.finder.find(a.query)
		a.match = 0
		a.gotoKey = findPos{}
	}
}

// gotoMatch 把当前匹配所在的块滚到可见处。
// markdown 视图没有查找高亮，只能定位到块；AnchorBlock 按名字返回块索引。
func (a *app) gotoMatch() {
	if len(a.matches) == 0 || a.match < 0 || a.match >= len(a.matches) {
		return
	}
	a.matchBlock = a.matches[a.match].block
	if a.matchBlock < 0 {
		return
	}
	a.anchorSeq++
	a.md.Anchor = fmt.Sprintf("find%d", a.anchorSeq)
	a.md.AnchorVersion++
}
