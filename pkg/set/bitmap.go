package set

import (
	"fmt"
	"iter"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

// Bitmap is an implementation of a mathematical set atop a bitmap.
//
// Its operations are orders of magnitude faster than hash-based sets.
// However, it only supports storing 64-bit unsigned integers.
//
// Its memory usage will be proportional to the largest integer stored.
// As such it will be memory-efficient when the domain of integers is
// small and the set of values is compact.
type Bitmap struct {
	bitmaps []uint64
	frozen  bool
}

// Bitmaps provides direct access to the bitmap's underlying slice of uint64s.
//
// This should be treated as read-only access. If any changes are made, there are no
// guarantees as to the set's correct behaviour.
func (set *Bitmap) Bitmaps() []uint64 {
	return set.bitmaps
}

// NewBitmap initializes a new set.
func NewBitmap(items ...uint64) *Bitmap {
	// Allocate at least a single uint64
	return NewBitmapWithCapacity(63, items...)
}

// NewBitmapWithCapacity initializes a new set able to store integers up to `upper`.
//
// `Upper` is the largest number the bitmap should be able to store. The actually allocated capacity
// can be slightly larger, as it will be rounded up to the nearest multiple of 64.
func NewBitmapWithCapacity(upper uint64, items ...uint64) *Bitmap {
	size := (upper + 1) / 64
	if (upper+1)%64 != 0 {
		size++
	}

	set := &Bitmap{
		bitmaps: make([]uint64, size),
	}

	set.Add(items...)

	return set
}

// Clone creates an independent copy of the bitmap set.
func (set *Bitmap) Clone() *Bitmap {
	clonedInner := make([]uint64, len(set.bitmaps))
	copy(clonedInner, set.bitmaps)

	return &Bitmap{
		bitmaps: clonedInner,
	}
}

// Items iterates over all items contained in the set.
func (set *Bitmap) Items() iter.Seq[uint64] {
	return func(yield func(uint64) bool) {
		for bitmapIdx, bitmap := range set.bitmaps {
			mask := uint64(1)
			for i := range 64 {
				if (bitmap & mask) != 0 {
					if !yield(uint64(bitmapIdx*64 + i)) {
						return
					}
				}

				mask = mask << 1
			}
		}
	}
}

// ItemSlice returns a slice of all items contained in the set.
func (set *Bitmap) ItemSlice() []uint64 {
	out := make([]uint64, 0, set.Size())

	for bitmapIdx, bitmap := range set.bitmaps {
		mask := uint64(1)
		for i := range 64 {
			if (bitmap & mask) != 0 {
				out = append(out, uint64(bitmapIdx*64+i))
			}

			mask = mask << 1
		}
	}

	return out
}

// Size returns the number of items contained in the set.
//
// Mind that this operation is O(n) in set.Capacity()
func (set *Bitmap) Size() int {
	out := 0

	for _, bitmap := range set.bitmaps {
		out += bits.OnesCount64(bitmap)
	}

	return out
}

// Add adds elements to the set.
func (set *Bitmap) Add(items ...uint64) {
	if set.frozen {
		panic("Set is frozen")
	}

	for _, item := range items {
		idx, offset := position(item)

		if len(set.bitmaps) <= idx {
			set.grow(item)
		}

		mask := (uint64(1) << offset)
		set.bitmaps[idx] = set.bitmaps[idx] | mask
	}
}

// Remove removes elements from the set.
func (set *Bitmap) Remove(items ...uint64) {
	if set.frozen {
		panic("Set is frozen")
	}

	for _, item := range items {
		idx, offset := position(item)

		if len(set.bitmaps) <= idx {
			// Nothing to remove
			continue
		}

		// 2^64 - 2, i.e. a uint64 of all 1s except for a zero in the LSB
		mask := uint64(18446744073709551614)
		mask = bits.RotateLeft64(mask, offset)
		set.bitmaps[idx] = set.bitmaps[idx] & mask
	}
}

// Contains checks whether all elements are present in the set.
func (set *Bitmap) Contains(items ...uint64) bool {
	for _, item := range items {
		idx, offset := position(item)

		if len(set.bitmaps) <= idx {
			return false
		}

		mask := (uint64(1) << offset)
		if set.bitmaps[idx]&mask == 0 {
			return false
		}
	}

	return true
}

// IsEqual returns whether `set` is equal to `other`.
//
// Set `A` is equal to set `B` if all items of `A` are contained in `B`, and all items of `B` are contained in `A`.
func (set *Bitmap) IsEqual(other *Bitmap) bool {
	longer := set
	shorter := other
	if len(set.bitmaps) < len(other.bitmaps) {
		longer, shorter = shorter, longer
	}

	// For those uint64 they have in common, any difference implies the sets differ.
	for i := 0; i < len(shorter.bitmaps); i++ {
		if longer.bitmaps[i] != shorter.bitmaps[i] {
			return false
		}
	}

	// For those uint64 the longer one has in addition, any '1' bit implies the sets differ.
	for i := len(shorter.bitmaps); i < len(longer.bitmaps); i++ {
		if bits.OnesCount64(longer.bitmaps[i]) != 0 {
			return false
		}
	}
	return true
}

// Wipe removes all elements stored in the set.
//
// This is much more efficient than `set.Remove(set.Items()...)`.
// It will not, however, free up memory. This is on purpose to prevent
// subsequent reallocations.
func (set *Bitmap) Wipe() {
	if set.frozen {
		panic("Set is frozen")
	}

	for i := 0; i < len(set.bitmaps); i++ {
		set.bitmaps[i] = 0
	}
}

// Union returns a new set which is the union of `set` and `other`.
//
// An element is in the union of two sets if it is present in at least one of the two sets.
func (set *Bitmap) Union(other *Bitmap) *Bitmap {
	longer := set
	shorter := other
	if len(set.bitmaps) < len(other.bitmaps) {
		longer, shorter = shorter, longer
	}

	out := NewBitmapWithCapacity(longer.Capacity())

	for i := 0; i < len(shorter.bitmaps); i++ {
		out.bitmaps[i] = shorter.bitmaps[i] | longer.bitmaps[i]
	}

	for i := len(shorter.bitmaps); i < len(longer.bitmaps); i++ {
		out.bitmaps[i] = longer.bitmaps[i]
	}

	return out
}

// InplaceUnion calculates the union of `set` and `other` in-place, by modifying `set`.
func (set *Bitmap) InplaceUnion(other *Bitmap) {
	if set.frozen {
		panic("Set is frozen")
	}

	upto := min(len(other.bitmaps), len(set.bitmaps))

	for i := range upto {
		set.bitmaps[i] = set.bitmaps[i] | other.bitmaps[i]
	}

	// If `set` was the longer of the two we are done, its remaining parts stay untouched.
	// Otherwise, we have to copy the ones from `other` over.
	if len(set.bitmaps) < len(other.bitmaps) {
		set.bitmaps = append(set.bitmaps, other.bitmaps[upto:]...)
	}
}

// Intersection returns a new set which is the intersection of `set` and `other`.
//
// An element is in the intersection of two sets if it is present in both of the two sets.
func (set *Bitmap) Intersection(other *Bitmap) *Bitmap {
	upto := min(len(set.bitmaps), len(other.bitmaps))
	capacity := min(set.Capacity(), other.Capacity())

	out := NewBitmapWithCapacity(capacity)

	for i := range upto {
		out.bitmaps[i] = set.bitmaps[i] & other.bitmaps[i]
	}

	return out
}

// IntersectionSize returns the size of the intersection of `set` and `other`.
//
// This method does not require allocation of heap memory.
func (set *Bitmap) IntersectionSize(other *Bitmap) int {
	size := 0
	upto := min(len(set.bitmaps), len(other.bitmaps))
	for i := range upto {
		size += bits.OnesCount64(set.bitmaps[i] & other.bitmaps[i])
	}

	return size
}

// InplaceIntersection calculates the intersection of `set` and `other` in-place, by modifying `set`.
func (set *Bitmap) InplaceIntersection(other *Bitmap) {
	if set.frozen {
		panic("Set is frozen")
	}

	upto := min(len(other.bitmaps), len(set.bitmaps))

	for i := range upto {
		set.bitmaps[i] = set.bitmaps[i] & other.bitmaps[i]
	}

	// If `set` was the longer of the two, we have to set all its trailing
	// uint64s to zero.
	for i := upto; i < len(set.bitmaps); i++ {
		set.bitmaps[i] = 0
	}
}

// Difference returns a new set which is the difference of `set` and `other`.
//
// An element is in the difference of sets `A` and `B` if it is present in `A`, but not in `B`.
func (set *Bitmap) Difference(other *Bitmap) *Bitmap {
	out := NewBitmapWithCapacity(set.Capacity())

	upto := min(len(other.bitmaps), len(set.bitmaps))

	for i := range upto {
		// Difference `A \ B` can be calculated as `A & (NOT B)`
		out.bitmaps[i] = set.bitmaps[i] & (^other.bitmaps[i])
	}

	for i := upto; i < len(set.bitmaps); i++ {
		out.bitmaps[i] = set.bitmaps[i]
	}

	return out
}

// InplaceDifference calculates the difference of `set` and `other` in-place, by modifying `set`.
func (set *Bitmap) InplaceDifference(other *Bitmap) {
	if set.frozen {
		panic("Set is frozen")
	}

	upto := min(len(other.bitmaps), len(set.bitmaps))

	for i := range upto {
		set.bitmaps[i] = set.bitmaps[i] & (^other.bitmaps[i])
	}
}

// SymmetricDifference returns the symmetric difference of `set` and `other`.
//
// The symmetric difference of two sets consists of all elements contained in one,
// but not both, of the sets.
func (set *Bitmap) SymmetricDifference(other *Bitmap) *Bitmap {
	union := set.Union(other)
	intersection := set.Intersection(other)

	return union.Difference(intersection)
}

// IsSubsetOf returns whether `set` is a subset of `other`.
//
// Set `A` is a subset of set `B` if all elements of `A` are contained in `B`.
func (set *Bitmap) IsSubsetOf(other *Bitmap) bool {
	upto := min(len(other.bitmaps), len(set.bitmaps))

	for i := range upto {
		// A \subset B <=> (A | B) == B
		// As: If (A | B) == B, then A did not have any bits set which B did not also have set.
		// Thus: A \subset B
		if set.bitmaps[i]|other.bitmaps[i] != other.bitmaps[i] {
			return false
		}
	}

	for i := upto; i < len(set.bitmaps); i++ {
		// If `set` has any elements set in these uint64s then
		// those elements are certainly not in `other`.
		if bits.OnesCount64(set.bitmaps[i]) != 0 {
			return false
		}
	}

	return true
}

// IsEmpty returns true if the set is empty.
func (set *Bitmap) IsEmpty() bool {
	// Could also be implemented as set.Size() == 0, but this allows an early
	// exit the moment the first element is found.
	for i := 0; i < len(set.bitmaps); i++ {
		if bits.OnesCount64(set.bitmaps[i]) != 0 {
			return false
		}
	}

	return true
}

// Powerset generates the powerset of `set`.
//
// The powerset of a set `A` is the set of all subsets of `A`.
func (set *Bitmap) Powerset() []Bitmap {
	powersetLength := uint(math.Pow(2, float64(set.Size())))
	out := make([]Bitmap, 0, powersetLength)

	collector := func(subset *Bitmap) bool {
		out = append(out, *subset)
		return true
	}
	set.PowersetIterator(collector)

	return out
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
	powersetLength := uint(math.Pow(2, float64(set.Size())))

	items := set.ItemSlice()

	for selector := range powersetLength {
		// Could save some bytes by using a lower capacity if the rightmost
		// element we will select (based on `selector`) is small enough, but... eh.
		subset := NewBitmapWithCapacity(set.Capacity())

		for itemIdx, item := range items {
			if isIthBitSet(selector, itemIdx) {
				subset.Add(item)
			}
		}

		cont := process(subset)
		if !cont {
			return
		}
	}
}

// PowersetSubsetOfSizeIterator generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// See [PowersetIterator] for more details.
func (set *Bitmap) PowersetSubsetOfSizeIterator(process func(subset *Bitmap) bool, sizeFilter int) {
	items := set.ItemSlice()

	upto := big.NewInt(2)
	upto.Lsh(upto, uint(len(items)-1)) // upto = 2^{len(items)}

	selectorIterator := NewPermutationIterator(sizeFilter)
	// While there's a next element, and it is < upto
	for selectorIterator.Next() && (selectorIterator.Value().Cmp(upto) == -1) {
		subset := NewBitmapWithCapacity(uint64(sizeFilter))
		selector := selectorIterator.Value()

		for itemIdx, item := range items {
			if selector.Bit(itemIdx) == 1 {
				subset.Add(item)
			}
		}

		cont := process(subset)
		if !cont {
			return
		}
	}
}

// PowersetSubsetOfSizeIterator64 generates the subset of the powerset of `set`
// such that each element has the requested cardinality.
//
// This is an optimized version of [PowersetSubsetOfSizeIterator] which only
// works as long as the set contains at most 64 items. An error is returned if
// this is not the case.
//
// See [PowersetIterator] for more details.
func (set *Bitmap) PowersetSubsetOfSizeIterator64(process func(subset *Bitmap) bool, sizeFilter int) error {
	items := set.ItemSlice()

	if len(items) > 64 {
		return fmt.Errorf("PowersetSubsetOfSizeIterator64 only works as long as the set has at most 64 items, but this one had %d", len(items))
	}

	upto := uint64(1) << len(items)

	selectorIterator, err := NewPermutationIterator64(sizeFilter)
	if err != nil {
		return err
	}
	// While there's a next element, and it is < upto
	for selectorIterator.Next() && (*selectorIterator.Value() < upto) {
		subset := NewBitmapWithCapacity(uint64(sizeFilter))
		selector := *selectorIterator.Value()

		mask := uint64(1)
		for _, item := range items {
			if selector&mask != 0 {
				subset.Add(item)
			}

			mask = mask << 1
		}

		cont := process(subset)
		if !cont {
			return nil
		}
	}

	return nil
}

// Capacity returns the largest integer the bitmap can accommodate.
func (set *Bitmap) Capacity() uint64 {
	return uint64(len(set.bitmaps))*64 - 1
}

// Freeze marks the bitmap as read-only.
//
// Any operation which would mutate a read-only bitmap will panic.
func (set *Bitmap) Freeze() {
	set.frozen = true
}

// Unfreeze marks a bitmap as read-write.
func (set *Bitmap) Unfreeze() {
	set.frozen = false
}

// IsFrozen returns whether the bitmap is read-only.
func (set *Bitmap) IsFrozen() bool {
	return set.frozen
}

func (set Bitmap) String() string {
	values := make([]string, 0, set.Size())

	for item := range set.Items() {
		values = append(values, strconv.FormatUint(item, 10))
	}

	return fmt.Sprintf("{%s}", strings.Join(values, ", "))
}

// Grow grows the bitmap so it can accommodate numbers up to `upper`.
//
// The actually allocated capacity can be slightly larger as it will be
// rounded up to the nearest multiple of 64.
//
// If the current size is already larger than requested, nothing happens.
func (set *Bitmap) grow(upper uint64) {
	if set.Capacity() >= upper {
		return
	}

	upper++
	newSize := upper / 64
	if upper%64 != 0 {
		newSize++
	}

	newBitmaps := make([]uint64, int(newSize)-len(set.bitmaps))
	set.bitmaps = append(set.bitmaps, newBitmaps...)
}

// Position returns the index of the int64 in the slice, as well as offset
// in the int64, where the item is stored.
func position(item uint64) (int, int) {
	index := item / 64
	offset := item % 64

	return int(index), int(offset)
}

// PermutationIterator iterates over the permutations of a bit sequence in
// lexicographic order.
//
// E.g. if the starting bit sequence is 0b1011, the next value will be 0b1100
// followed by 0b1101, then 0b1110, 0b10011 and so on.
//
// If starting with a bit sequence where the `k` least-significant bits are set to `1` while
// all other bits are set to `0`, this can be used to generate all permutations of n-bit
// sequences where `k` bits are set, in order.
//
// This iterator will not terminate on its own. It is up to the caller to stop calling `.Next()`
// at some point.
//
// Based on https://graphics.stanford.edu/~seander/bithacks.html#NextBitPermutation.
type PermutationIterator struct {
	initial big.Int
	current *big.Int

	// We keep copies of these around so we needn't
	// re-allocate them on every call to .Next()
	v       *big.Int
	vSub    *big.Int
	tmp     *big.Int
	t       *big.Int
	tNot    *big.Int
	tNotNeg *big.Int
	w       *big.Int
}

// NewPermutationIterator returns a new instance of PermutationIterator for
// iterating over all bit sequences with `numberOfOneBits` of bits of value one.
func NewPermutationIterator(numberOfOneBits int) PermutationIterator {
	one := big.NewInt(1)

	initialSelector := big.Int{}
	for range numberOfOneBits {
		// initialSelector = (initialSelector << 1) | 1
		initialSelector.Lsh(&initialSelector, 1).Or(&initialSelector, one)
	}
	// initialSelector will now be all zeroes, except for the `sizeFilter` least-significant
	// bits which are set to one.

	return PermutationIterator{
		initial: initialSelector,
		current: nil,
		v:       &big.Int{},
		vSub:    &big.Int{},
		tmp:     &big.Int{},
		t:       &big.Int{},
		tNot:    &big.Int{},
		tNotNeg: &big.Int{},
		w:       &big.Int{},
	}
}

// Reset resets the iterator's state to the inital state.
func (it *PermutationIterator) Reset() {
	it.current = nil
	it.v = &big.Int{}
	it.vSub = &big.Int{}
	it.tmp = &big.Int{}
	it.t = &big.Int{}
	it.tNot = &big.Int{}
	it.tNotNeg = &big.Int{}
	it.w = &big.Int{}
}

// Next advances the iterator.
//
// After calling this method, the new value can be accessed using [Value].
//
// The returned value is always `true`.
func (it *PermutationIterator) Next() bool {
	if it.current == nil {
		it.current = &it.initial
		return true
	}

	one := big.NewInt(1)

	it.v.Set(it.current)

	// t = v | (v - 1)
	// t is now the value of v with all of v's leading zeroes set to 1.
	it.vSub.Sub(it.v, one)
	it.t.Or(it.v, it.vSub)

	trailingZeroCount := it.v.TrailingZeroBits()
	// I won't claim to understand this
	// w = (t + 1) | (((^t & -^t) -1) >> (trailingZeroCount + 1))
	it.w.Add(it.t, one) // w = (t+1)

	it.tNot.Not(it.t) // ^t

	it.tNotNeg.Neg(it.tNot) // -^t

	it.tmp.And(it.tNot, it.tNotNeg).Sub(it.tmp, one) // (^t & -^t) - 1
	it.tmp.Rsh(it.tmp, trailingZeroCount+1)          // ((^t & -^t) - 1) >> (trailingZeroCount + 1)

	it.w.Or(it.w, it.tmp) // w = (t + 1) | (((^t & -^t) - 1) >> (trailingZeroCount + 1))

	it.current = it.w
	return true
}

// Value returns the current value of the iterator.
func (it *PermutationIterator) Value() *big.Int {
	return it.current
}

// PermutationIterator64 iterates over the permutations of a bit sequence in
// lexicographic order.
//
// This is a special case of [PerformanceIterator], which only supports
// iterating on bit sequences of length 64, but with significantly improved
// performance.
type PermutationIterator64 struct {
	initial uint64
	current uint64
}

// NewPermutationIterator64 returns a new instance of PermutationIterator64 for
// iterating over all bit sequences with `numberOfOneBits` of bits of value one.
//
// Returns an error if `numberOfOneBits` is below 1 or exceeds 64.
func NewPermutationIterator64(numberOfOneBits int) (PermutationIterator64, error) {
	if numberOfOneBits > 64 || numberOfOneBits < 1 {
		return PermutationIterator64{}, fmt.Errorf("numberOfOneBits must be between 1 and 64, got %d", numberOfOneBits)
	}

	selector := uint64(1)
	for range numberOfOneBits - 1 {
		selector = (selector << 1) | 1
	}

	// Selector is now all zeroes, except for the `numberOfOneBits`
	// least-significant bits which are set to one.

	return PermutationIterator64{
		initial: selector,
	}, nil
}

// Reset resets the iterator's state to the inital state.
func (it *PermutationIterator64) Reset() {
	it.current = 0
}

// Next advances the iterator.
//
// After calling this method, the new value can be accessed using [Value].
//
// The returned value is always `true`.
func (it *PermutationIterator64) Next() bool {
	if it.current == 0 {
		it.current = it.initial
		return true
	}

	v := it.current

	// t is now v, with all of v's leading zeroes set to 1
	t := v | (v - 1)

	trailingZeroCount := uint64(bits.TrailingZeros64(v))
	w := (t + 1) | (((^t & -^t) - 1) >> (trailingZeroCount + 1))

	it.current = w

	return true
}

// Value returns the current value of the iterator.
func (it *PermutationIterator64) Value() *uint64 {
	if it.current == 0 {
		return nil
	}
	out := &it.current
	if out == nil {
		panic("Out was nil, what")
	}
	return out

}
