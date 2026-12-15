package table

import "github.com/egoist/mygo/ui"

const overscanRows = 3

func fixedRowWindow(offset, height, rowHeight float32, total int) (start, end int) {
	offset = max(0, offset)
	limit := float32(total)
	start = max(0, int(min(offset/rowHeight, limit))-overscanRows)
	end = min(total, int(min((offset+height)/rowHeight, limit))+1+overscanRows)
	return start, end
}

// scrollToRow locates the pending keyboard target in the latest row order.
func (st *tableState) scrollToRow(rows []Row, visible []int, rowHeight, height float32) {
	for i, ri := range visible {
		if !rows[ri].Disabled && rowStateKey(rows[ri], ri) == st.focusRow {
			top := float32(i) * rowHeight
			st.scroll.Y = min(top, max(st.scroll.Y, top+rowHeight-height))
			return
		}
	}
	st.focusRow = ""
}

func fixedRowNavigation(row ui.Element, position int, visible []int, rows []Row) int {
	step := 0
	switch {
	case row.Shortcut(0, ui.KeyUp):
		step = -1
	case row.Shortcut(0, ui.KeyDown):
		step = 1
	default:
		return -1
	}
	for i := position + step; i >= 0 && i < len(visible); i += step {
		if index := visible[i]; !rows[index].Disabled {
			return index
		}
	}
	return -1
}
