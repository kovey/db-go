package table

func (p *PartitionOperates) Empty() bool {
	return len(p.operates) == 0
}
