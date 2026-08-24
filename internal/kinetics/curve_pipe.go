package kinetics

type curvePipe struct {
	open bool
	tags map[int]string
}

func newCurvePipe() *curvePipe {
	return &curvePipe{open: true, tags: make(map[int]string, 4)}
}

func (p *curvePipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *curvePipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealCurvePipe(label string) {
	p := newCurvePipe()
	p.Close()
	p.tag(0, label)
}
