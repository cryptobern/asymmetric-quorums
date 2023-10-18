package set

// Bitmap is an implementation of a mathematical set atop a bitmap.
//
// Its operations are orders of magnitude faster than hash-based sets.
// However it only supports storing 64-bit integers.
//
// Its memory usage will be proportional to the largest integer stored.
// As such it will be memory-efficient when the domain of integers is
// small and the set of values is compact.
type Bitmap struct {
}

// NewBitmap initializes a new set.
func NewBitmap(items ...int64) *Bitmap {
	return &Bitmap{}
}

// NewBitmapWithCapacity initializes a new set with given capacity.
func NewBitmapWithCapacity(capacity int, items ...int64) *Bitmap {
	return &Bitmap{}
}

// Items returns a slice of all items contained in the set.
func (set *Bitmap) Items() []int64 {
	return []int64{}
}

// Size returns the number of items contained in the set.
func (set *Bitmap) Size() int {
	return 0
}

// Add adds elements to the set.
func (set *Bitmap) Add(items ...int64) {
}

// Remove removes elements from the set.
func (set *Bitmap) Remove(items ...int64) {
}

// Contains checks whether all elements are present in the set.
func (set *Bitmap) Contains(items ...int64) bool {
	return false
}

// Union returns a new set which is the union of `set` and `other`.
//
// An element is in the union of two sets if it is present in at least one of the two sets.
func (set *Bitmap) Union(other *Bitmap) *Bitmap {
	return NewBitmap()
}

// Intersection returns a new set which is the intersection of `set` and `other`.
//
// An element is in the intersetion of two sets if it is present in both of the two sets.
func (set *Bitmap) Intersection(other *Bitmap) *Bitmap {
	return NewBitmap()
}

// Difference returns a new set which is the difference of `set` and `other`.
//
// An element is in the difference of sets `A` and `B` if it is present in `A`, but not in `B`.
func (set *Bitmap) Difference(other *Bitmap) *Bitmap {
	return NewBitmap()
}

// SymmetricDifference returns the symmetric difference of `set` and `other`.
//
// The symmetric difference of two sets consists of all elements contained in one,
// but not both, of the sets.
func (set *Bitmap) SymmetricDifference(other *Bitmap) *Bitmap {
	return NewBitmap()
}

// IsSubsetOf returns whether `set` is a subset of `other`.
//
// Set `A` is a subset of set `B` if all elements of `A` are contained in `B`.
func (set *Bitmap) IsSubsetOf(other *Bitmap) bool {
	return false
}

// IsEqual returns whether `set` is equal to `other`.
//
// Set `A` is equal to set `B` if all items of `A` are contained in `B`, and all items of `B` are contained in `A`.
func (set *Bitmap) IsEqual(other *Bitmap) bool {
	return false
}

// IsEmpty returns true if the set is empty.
func (set *Bitmap) IsEmpty() bool {
	return false
}

// Powerset generates the powerset of `set`.
//
// The powerset of a set `A` is the set of all subsets of `A`.
func (set *Bitmap) Powerset() []Bitmap {
	return make([]Bitmap, 0)
}

// PowersetIterator generates the powerset of `set`.
//
// Rather than returning the powerset as a slice, each element is passed to `process`.
// Generation of the powerset happens lazily, one element at a time. Generation continues
// as long as `process` returns true, and aborts the first time it returns false.
//
// If `cardinalityFilter` is not null, then only the subset of the powerset such that
// each element has the given cardinality is generated.
//
// See [Powerset] for more details.
func (set *Bitmap) PowersetIterator(process func(subset *Bitmap) bool) {
}

// PowersetSubsetOfSizeIterator generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// See [PowersetIterator] for more details.
func (set *Bitmap) PowersetSubsetOfSizeIterator(process func(subset *Bitmap) bool, sizeFilter *int) {
}

func (set Bitmap) String() string {
	return ""
}
