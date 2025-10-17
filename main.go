package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Cell struct {
	Raw string
	Val any
}

type Sheet struct {
	cells   map[string]*Cell
	deps    map[string]map[string]struct{}
	revDeps map[string]map[string]struct{}
	dirty   map[string]struct{}
}

func NewSheet() *Sheet {
	return &Sheet{
		cells:   make(map[string]*Cell),
		deps:    make(map[string]map[string]struct{}),
		revDeps: make(map[string]map[string]struct{}),
		dirty:   make(map[string]struct{}),
	}
}

func (s *Sheet) SetCell(name, raw string) {
	name = strings.ToUpper(name)

	oldDeps := s.deps[name]
	newDeps := s.extractDeps(raw)

	s.deps[name] = newDeps
	for dep := range oldDeps {
		delete(s.revDeps[dep], name)
	}

	for dep := range newDeps {
		if s.revDeps[dep] == nil {
			s.revDeps[dep] = make(map[string]struct{})
		}

		s.revDeps[dep][name] = struct{}{}
	}

	s.cells[name] = &Cell{Raw: raw}

	dirtySet := s.collectDependencies(name)
	for c := range dirtySet {
		s.dirty[c] = struct{}{}
	}

	s.Recalculate()
}

func (s *Sheet) GetCell(name string) (any, error) {
	name = strings.ToUpper(name)
	cell, ok := s.cells[name]

	if !ok {
		return nil, nil
	}

	return cell.Val, nil
}

func (s *Sheet) extractDeps(raw string) map[string]struct{} {
	deps := make(map[string]struct{})
	if !strings.HasPrefix(raw, "=") {
		return deps
	}

	tokens := tokenize(raw[1:])
	for _, tok := range tokens {
		if tok.typ == tokIdent {
			deps[strings.ToUpper(tok.val)] = struct{}{}
		}
	}

	return deps
}

func (s *Sheet) collectDependencies(name string) map[string]struct{} {
	visited := make(map[string]struct{})
	visited[name] = struct{}{}

	queue := []string{name}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for dep := range s.revDeps[curr] {
			if _, ok := visited[dep]; !ok {
				visited[dep] = struct{}{}
				queue = append(queue, dep)
			}
		}
	}

	return visited
}

func (s *Sheet) topoSort() ([]string, error) {
	inDeg := make(map[string]int)
	nodes := make(map[string]struct{})

	for n := range s.dirty {
		nodes[n] = struct{}{}
	}

	for n := range nodes {
		inDeg[n] = 0

		for dep := range s.deps[n] {
			if _, ok := nodes[dep]; ok {
				inDeg[n]++
			}
		}
	}

	var queue []string
	for n, deg := range inDeg {
		if deg == 0 {
			queue = append(queue, n)
		}
	}

	var order []string
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		order = append(order, curr)

		for dep := range s.revDeps[curr] {
			if _, ok := inDeg[dep]; ok {
				inDeg[dep]--

				if inDeg[dep] == 0 {
					queue = append(queue, dep)
				}
			}
		}
	}

	if len(order) != len(nodes) {
		return nil, errors.New("circular dependency detected")
	}

	return order, nil
}

func (s *Sheet) Recalculate() {
	order, err := s.topoSort()
	if err != nil {
		fmt.Println("Error while recalculating: ", err)
		return
	}

	for _, name := range order {
		val, err := s.evalCell(name)
		if err != nil {
			fmt.Printf("%s error: %v\n", name, err)
			s.cells[name].Val = nil
		} else {
			s.cells[name].Val = val
		}

		delete(s.dirty, name)
	}
}

func (s *Sheet) evalCell(name string) (any, error) {
	cell := s.cells[name]
	raw := strings.TrimSpace(cell.Raw)
	if raw == "" {
		return nil, nil
	}

	if strings.HasPrefix(raw, "=") {
		tokens := tokenize(raw[1:])
		p := &parser{tokens: tokens, pos: 0, sheet: s}

		return p.parseExpression()
	}

	if v, err := strconv.ParseFloat(raw, 64); err == nil {
		return v, nil
	}

	if strings.EqualFold(raw, "true") {
		return true, nil
	}

	if strings.EqualFold(raw, "false") {
		return false, nil
	}

	return raw, nil
}

func main() {
	s := NewSheet()

	s.SetCell("A1", "10")
	s.SetCell("A2", "5")
	s.SetCell("A3", "=A1 + A2 * 2")
	fmt.Println("A3 =", s.cells["A3"].Val)

	s.SetCell("A1", "20")
	fmt.Println("After A1=20 -> A3 =", s.cells["A3"].Val)

	s.SetCell("B1", `"hello"`)
	s.SetCell("B2", "true")
	s.SetCell("B3", "=A1 + 3")

	fmt.Println("B1 =", s.cells["B1"].Raw)
	fmt.Println("B2 =", s.cells["B2"].Raw)
	v2, _ := s.GetCell("B3")
	fmt.Println("B3 =", v2)
}
