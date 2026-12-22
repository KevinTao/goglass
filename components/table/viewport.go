package table

const overscanRows = 3

func fixedRowWindow(offset, height, rowHeight float32, total int) (start, end int) {
	offset = max(0, offset)
	limit := float32(total)
	start = max(0, int(min(offset/rowHeight, limit))-overscanRows)
	end = min(total, int(min((offset+height)/rowHeight, limit))+1+overscanRows)
	return start, end
}
