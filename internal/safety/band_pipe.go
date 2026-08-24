package safety

import "fmt"

type bandPipe struct {
	open bool
	tags map[int]string
}

func newBandPipe() *bandPipe {
	return &bandPipe{open: true, tags: make(map[int]string, 4)}
}

func (p *bandPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *bandPipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealBandPipe(b Band) {
	p := newBandPipe()
	p.Close()
	p.tag(0, fmt.Sprintf("%.3f", b.Yield))
}
