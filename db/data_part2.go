package db

func (p *PageInfo[T]) List() []T {
	return p.list
}

func (p *PageInfo[T]) TotalPage() uint64 {
	return p.totalPage
}

func (p *PageInfo[T]) TotalCount() uint64 {
	return p.totalCount
}

func (p *PageInfo[T]) Set(total, pageSize uint64) {
	p.totalCount = total
	if pageSize == 0 {
		p.totalPage = 0
		return
	}
	p.totalPage = p.totalCount / pageSize
	if p.totalCount%pageSize != 0 {
		p.totalPage++
	}
}
