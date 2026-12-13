package borrow

import "fmt"

// SlotKind identifies how a variable is typed in Sugar.
type SlotKind int

const (
	SlotInt SlotKind = iota
	SlotOwned
	SlotBorrowed
)

// Slot stores fast-check state for a single declared variable.
type Slot struct {
	Name       string
	Kind       SlotKind
	Moved      bool
	ImmBorrows uint32
	MutBorrow  bool
}

// Buffer holds preallocated variable slots and owned cleanup order for O(n) checking.
type Buffer struct {
	slots      []Slot
	indexByVar map[string]int
	ownedOrder []int
}

// NewBuffer creates a borrow buffer with pre-sized capacity for fast linear scans.
func NewBuffer(capacity int) *Buffer {
	if capacity < 8 {
		capacity = 8
	}
	return &Buffer{
		slots:      make([]Slot, 0, capacity),
		indexByVar: make(map[string]int, capacity),
		ownedOrder: make([]int, 0, capacity/2+1),
	}
}

// Declare registers a new variable slot in O(1).
func (b *Buffer) Declare(name string, kind SlotKind) error {
	if _, exists := b.indexByVar[name]; exists {
		return fmt.Errorf("duplicate variable declaration %q", name)
	}
	idx := len(b.slots)
	b.slots = append(b.slots, Slot{
		Name: name,
		Kind: kind,
	})
	b.indexByVar[name] = idx
	if kind == SlotOwned {
		b.ownedOrder = append(b.ownedOrder, idx)
	}
	return nil
}

// Lookup returns a pointer to a slot by name in O(1).
func (b *Buffer) Lookup(name string) (*Slot, bool) {
	idx, ok := b.indexByVar[name]
	if !ok {
		return nil, false
	}
	return &b.slots[idx], true
}

// CheckRead verifies a variable can be read (not moved).
func (b *Buffer) CheckRead(name string) error {
	s, ok := b.Lookup(name)
	if !ok {
		return fmt.Errorf("unknown variable %q", name)
	}
	if s.Moved {
		return fmt.Errorf("use of moved value %q", name)
	}
	return nil
}

// MarkMove validates and marks an owned variable as moved.
func (b *Buffer) MarkMove(name string) error {
	s, ok := b.Lookup(name)
	if !ok {
		return fmt.Errorf("cannot move unknown variable %q", name)
	}
	if s.Moved {
		return fmt.Errorf("use of moved value %q", name)
	}
	if s.MutBorrow || s.ImmBorrows > 0 {
		return fmt.Errorf("cannot move %q while borrowed", name)
	}
	if s.Kind == SlotOwned {
		s.Moved = true
	}
	return nil
}

// AcquireImmBorrow records a shared immutable borrow in O(1).
func (b *Buffer) AcquireImmBorrow(name string) error {
	s, ok := b.Lookup(name)
	if !ok {
		return fmt.Errorf("cannot borrow unknown variable %q", name)
	}
	if s.Moved {
		return fmt.Errorf("cannot borrow moved value %q", name)
	}
	if s.MutBorrow {
		return fmt.Errorf("cannot borrow %q as immutable while mutably borrowed", name)
	}
	s.ImmBorrows++
	return nil
}

// ReleaseImmBorrow decrements an active immutable borrow count in O(1).
func (b *Buffer) ReleaseImmBorrow(name string) {
	if s, ok := b.Lookup(name); ok && s.ImmBorrows > 0 {
		s.ImmBorrows--
	}
}

// AcquireMutBorrow records an exclusive mutable borrow in O(1).
func (b *Buffer) AcquireMutBorrow(name string) error {
	s, ok := b.Lookup(name)
	if !ok {
		return fmt.Errorf("cannot borrow unknown variable %q", name)
	}
	if s.Moved {
		return fmt.Errorf("cannot borrow moved value %q", name)
	}
	if s.MutBorrow {
		return fmt.Errorf("cannot borrow %q as mutable more than once", name)
	}
	if s.ImmBorrows > 0 {
		return fmt.Errorf("cannot borrow %q as mutable while immutably borrowed", name)
	}
	s.MutBorrow = true
	return nil
}

// ReleaseMutBorrow releases an active mutable borrow in O(1).
func (b *Buffer) ReleaseMutBorrow(name string) {
	if s, ok := b.Lookup(name); ok {
		s.MutBorrow = false
	}
}

// OwnedNamesInReverse returns non-moved owned variable names in reverse declaration order.
func (b *Buffer) OwnedNamesInReverse() []string {
	var names []string
	for i := len(b.ownedOrder) - 1; i >= 0; i-- {
		s := b.slots[b.ownedOrder[i]]
		if s.Kind == SlotOwned && !s.Moved {
			names = append(names, s.Name)
		}
	}
	return names
}
