package ids

import (
	"fmt"
	"sync"
)

type Generator struct {
	mu     sync.Mutex
	values map[string]int
}

func NewGenerator() *Generator { return &Generator{values: make(map[string]int)} }

func (g *Generator) Next(prefix string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.values[prefix]++
	return fmt.Sprintf("%s-%06d", prefix, g.values[prefix])
}
