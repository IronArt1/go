package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Priority int

const (
	Low Priority = iota
	Medium
	High
	Critical
)

func (p Priority) String() string {
	return [...]string{"Low", "Medium", "High", "Critical"}[p]
}

type Task struct {
	ID       int
	Name     string
	Priority Priority
	Tags     []string
	Done     bool
}

type Scheduler struct {
	tasks  []Task
	nextID int
}

func NewScheduler(capacity int) *Scheduler {
	return &Scheduler{
		tasks:  make([]Task, 0, capacity),
		nextID: 1,
	}
}

func (s *Scheduler) Add(name string, p Priority, tags ...string) *Task {
	task := Task{
		ID:       s.nextID,
		Name:     name,
		Priority: p,
		Tags:     append([]string(nil), tags...), // defensive copy of variadic slice
	}
	s.nextID++
	s.tasks = append(s.tasks, task)
	return &s.tasks[len(s.tasks)-1]
}

func (s *Scheduler) FilterInPlace(keep func(Task) bool) {
	n := s.tasks[:0]
	for _, t := range s.tasks {
		if keep(t) {
			n = append(n, t)
		}
	}
	// Zero out the tail to release references (matters for pointer-containing structs).
	for i := len(n); i < len(s.tasks); i++ {
		s.tasks[i] = Task{}
	}
	s.tasks = n
}

func (s *Scheduler) TopN(n int) []Task {
	if n <= 0 || len(s.tasks) == 0 {
		return nil
	}
	if n > len(s.tasks) {
		n = len(s.tasks)
	}

	scratch := make([]Task, len(s.tasks))
	copy(scratch, s.tasks)

	// legasy is
	// sort.SliceStable(scratch, func(i, j int) bool {
	// 	return scratch[i].Priority > scratch[j].Priority
	// })
	slices.SortStableFunc(scratch, func(a, b Task) int {
		return cmp.Compare(b.Priority, a.Priority)
	})

	return scratch[:n]
}

func (s *Scheduler) Chunk(size int) [][]Task {
	if size <= 0 {
		return nil
	}
	var chunks [][]Task
	for start := 0; start < len(s.tasks); start += size {
		end := start + size
		if end > len(s.tasks) {
			end = len(s.tasks)
		}
		chunks = append(chunks, s.tasks[start:end])
	}
	return chunks
}

func (s *Scheduler) GroupAndSortedByTag() []Task {
	index := make(map[string][]int)
	tags := make([]string, 0)
	for i, t := range s.tasks {
		for _, tag := range t.Tags {
			tags = append(tags, tag)
			index[tag] = append(index[tag], i)
		}
	}

	slices.Sort(tags)

	//slices.SortFunc(s.tasks, func(a,b Task) int {
	// return cmp.Compare(a.Name, b.Name) })
	sorted := s.tasks[:0]
	for _, tag := range tags {
		for _, taskIdx := range index[tag] {
			sorted = append(sorted, s.tasks[taskIdx])
		}
	}

	return sorted
}

func DedupeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := tags[:0]
	for _, t := range tags {
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}

func (s *Scheduler) InsertAt(i int, task Task) {
	if i < 0 || i > len(s.tasks) {
		panic("index out of range")
	}
	s.tasks = append(s.tasks, Task{}) // grow by 1
	copy(s.tasks[i+1:], s.tasks[i:])  // shift right
	s.tasks[i] = task
}

func (s *Scheduler) RemoveAt(i int) Task {
	removed := s.tasks[i]
	copy(s.tasks[i:], s.tasks[i+1:]) // shift left
	s.tasks[len(s.tasks)-1] = Task{} // clear last slot
	s.tasks = s.tasks[:len(s.tasks)-1]
	return removed
}

func (s *Scheduler) Len() int { return len(s.tasks) }

func (s *Scheduler) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Scheduler (%d tasks, cap=%d)\n", len(s.tasks), cap(s.tasks))
	for _, t := range s.tasks {
		fmt.Fprintf(&b, "  [%d] %-18s prio=%-8s tags=%v done=%v\n",
			t.ID, t.Name, t.Priority, t.Tags, t.Done)
	}
	return b.String()
}

func main() {
	start := time.Now()
	s := NewScheduler(16)

	s.Add("Write report", High, "docs", "urgent", "docs")
	s.Add("Fix login bug", Critical, "backend", "urgent")
	s.Add("Refactor parser", Medium, "backend", "cleanup")
	s.Add("Reply to email", Low, "comms")
	s.Add("Deploy hotfix", Critical, "ops", "urgent")
	s.Add("Update README", Low, "docs")
	s.Add("Review PR", Medium, "backend", "review")

	for i := range s.tasks {
		s.tasks[i].Tags = DedupeTags(s.tasks[i].Tags)
	}

	fmt.Println(s)

	fmt.Println("Top 3 by priority:")
	for _, t := range s.TopN(3) {
		fmt.Printf("  - %s (%s)\n", t.Name, t.Priority)
	}

	fmt.Println("\nChunks of 3 (shared backing array):")
	for i, chunk := range s.Chunk(3) {
		fmt.Printf("  chunk %d: %d tasks\n", i, len(chunk))
	}

	fmt.Println("\nTasks grouped by tag:")
	output := s.GroupAndSortedByTag()
	fmt.Println(output)
	// tags := make([]string, 0, len(groups))
	// for _, tag := range groups {
	// 	tags = append(tags, tag)
	// }
	// sort.Strings(tags)
	// for _, tag := range tags {
	// 	var names []string
	// 	for _, idx := range groups[tag] {
	// 		names = append(names, s.tasks[idx].Name)
	// 	}
	// 	fmt.Printf("  %-8s -> %v\n", tag, names)
	// }

	s.FilterInPlace(func(t Task) bool { return t.Priority >= Medium && !t.Done })
	fmt.Println("\nAfter FilterInPlace (keep Medium+ and not done):")
	fmt.Println(s)

	s.InsertAt(0, Task{ID: 999, Name: "Injected", Priority: Critical})
	removed := s.RemoveAt(2)
	fmt.Printf("Removed task: %s\n", removed.Name)
	fmt.Println(s)

	fmt.Printf("Elapsed: %v\n", time.Since(start))
}
