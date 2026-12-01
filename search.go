package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// findHit 是一处匹配：源文本里的字节范围，以及它所在的块。
type findHit struct {
	start, end int
	block      int
}

// finder 缓存解析结果，避免每敲一个字就重新解析整篇文稿。
type finder struct {
	src   string
	lower string
	doc   *parser.Document
}

// load 在文稿变化时重新解析。返回是否重建过。
func (f *finder) load(src string) bool {
	if f.doc != nil && f.src == src {
		return false
	}
	f.src = src
	f.lower = strings.ToLower(src)
	f.doc = parser.Parse(src)
	return true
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
	for off := 0; off <= len(f.lower); {
		i := strings.Index(f.lower[off:], q)
		if i < 0 {
			break
		}
		start := off + i
		hits = append(hits, findHit{start: start, end: start + len(q), block: f.blockAt(start)})
		off = start + len(q)
	}
	return hits
}

// blockAt 返回包含该字节偏移的顶层块索引。
func (f *finder) blockAt(off int) int {
	if f.doc == nil || f.doc.Len() == 0 {
		return -1
	}
	for i := 0; i < f.doc.Len(); i++ {
		b := f.doc.Block(i)
		if off >= b.Start && off < b.End {
			return i
		}
	}
	return f.doc.Len() - 1
}

// search 在当前文稿里查找，更新匹配列表；查询或文稿变化时把当前匹配复位。
func (a *app) search() {
	rebuild := a.finder.load(a.src)
	if rebuild || a.query != a.lastQuery {
		a.lastQuery = a.query
		a.matches = a.finder.find(a.query)
		a.match = 0
		a.gotoKey = ""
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
