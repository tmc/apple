// Code generated from Apple documentation for CoreText. DO NOT EDIT.

package coretext

import (
	"unsafe"
)

// C struct types

// ALMXGlyphEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/ALMXGlyphEntry
type ALMXGlyphEntry struct {
	GlyphIndexOffset  int16
	HorizontalAdvance int16
	XOffsetToHOrigin  int16
	VerticalAdvance   int16
	YOffsetToVOrigin  int16
}

// ALMXHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/ALMXHeader
type ALMXHeader struct {
	Version    int32
	Flags      uint16
	NMasters   uint16
	FirstGlyph uint16
	LastGlyph  uint16
	Lookup     SFNTLookupTable
}

// AnchorPoint
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/AnchorPoint
type AnchorPoint struct {
	X int16
	Y int16
}

// AnchorPointTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/AnchorPointTable
type AnchorPointTable struct {
	NPoints uint32
	Points  [1]AnchorPoint
}

// AnkrTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/AnkrTable
type AnkrTable struct {
	Version                uint16
	Flags                  uint16
	LookupTableOffset      uint32
	AnchorPointTableOffset uint32
}

// BslnFormat0Part
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/BslnFormat0Part
type BslnFormat0Part struct {
	Deltas [32]int16
}

// BslnFormat1Part
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/BslnFormat1Part
type BslnFormat1Part struct {
	Deltas      [32]int16
	MappingData SFNTLookupTable
}

// BslnFormat2Part
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/BslnFormat2Part
type BslnFormat2Part struct {
	StdGlyph  uint16
	CtlPoints [32]int16
}

// BslnFormat3Part
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/BslnFormat3Part
type BslnFormat3Part struct {
	StdGlyph    uint16
	CtlPoints   [32]int16
	MappingData SFNTLookupTable
}

// BslnFormatUnion is a C union type.
type BslnFormatUnion [42]uint16

// Fmt0Part returns the union interpreted as *BslnFormat0Part.
// The returned pointer aliases the receiver's memory.
func (u *BslnFormatUnion) Fmt0Part() *BslnFormat0Part {
	return (*BslnFormat0Part)(unsafe.Pointer(u))
}

// Fmt1Part returns the union interpreted as *BslnFormat1Part.
// The returned pointer aliases the receiver's memory.
func (u *BslnFormatUnion) Fmt1Part() *BslnFormat1Part {
	return (*BslnFormat1Part)(unsafe.Pointer(u))
}

// Fmt2Part returns the union interpreted as *BslnFormat2Part.
// The returned pointer aliases the receiver's memory.
func (u *BslnFormatUnion) Fmt2Part() *BslnFormat2Part {
	return (*BslnFormat2Part)(unsafe.Pointer(u))
}

// Fmt3Part returns the union interpreted as *BslnFormat3Part.
// The returned pointer aliases the receiver's memory.
func (u *BslnFormatUnion) Fmt3Part() *BslnFormat3Part {
	return (*BslnFormat3Part)(unsafe.Pointer(u))
}

// BslnTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/BslnTable
type BslnTable struct {
	Version         int32
	Format          BslnTableFormat
	DefaultBaseline uint16
	Parts           BslnFormatUnion
}

// CTParagraphStyleSetting - This structure is used to alter the paragraph style.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/CTParagraphStyleSetting
type CTParagraphStyleSetting struct {
	Spec      CTParagraphStyleSpecifier // The specifier of the setting. See [CTParagraphStyleSpecifier](<https://developer.apple.com/documentation/CoreText/CTParagraphStyleSpecifier>) for possible values.
	ValueSize uintptr                   // The size of the value pointed to by the `value` field. This value must match the size of the value required by the [CTParagraphStyleSpecifier] set in the `spec` field.
	Value     unsafe.Pointer            // A reference to the value of the setting specified by the `spec` field. The value must be in the proper range for the `spec` value and at least as large as the size specified in `valueSize`.

}

// CTRunDelegateCallbacks - A structure holding pointers to callbacks implemented by the run delegate.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/CTRunDelegateCallbacks
type CTRunDelegateCallbacks struct {
	Version int // The version number of the callbacks being passed in as a parameter to [CTRunDelegateCreate(_:_:)](<https://developer.apple.com/documentation/CoreText/CTRunDelegateCreate(_:_:)>). The initial version is [kCTRunDelegateVersion1](<https://developer.apple.com/documentation/CoreText/kCTRunDelegateVersion1>).
	// C: CTRunDelegateDeallocateCallback (void (*)(void *))
	Dealloc uintptr // The callback invoked when the retain count of a CTRunDelegate reaches 0 and the CTRunDelegate is deallocated. This callback may be [NULL].
	// C: CTRunDelegateGetAscentCallback (double (*)(void *))
	GetAscent uintptr // The callback invoked to request the run delegate to determine and return the typographic ascent of glyphs in the run. This callback may be [NULL], which is equivalent to a `getAscent` callback that always returns 0.
	// C: CTRunDelegateGetDescentCallback (double (*)(void *))
	GetDescent uintptr // The callback invoked to request the run delegate to determine and return the typographic descent of glyphs in the run. This callback may be [NULL], which is equivalent to a `getDescent` callback that always returns 0.
	// C: CTRunDelegateGetWidthCallback (double (*)(void *))
	GetWidth uintptr // The callback invoked to request the run delegate to determine and return the typographic width of glyphs in the run. This callback may be [NULL], which is equivalent to a `getWidth` callback that always returns 0.

}

// FontVariation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/FontVariation
type FontVariation struct {
	Name  uint32
	Value int32
}

// JustDirectionTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustDirectionTable
type JustDirectionTable struct {
	JustClass          uint16
	WidthDeltaClusters uint16
	Postcomp           uint16
	Lookup             SFNTLookupTable
}

// JustPCAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPCAction
type JustPCAction struct {
	ActionCount uint32
	Actions     [1]JustPCActionSubrecord
}

// JustPCActionSubrecord
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPCActionSubrecord
type JustPCActionSubrecord struct {
	TheClass uint16
	TheType  JustPCActionType
	Length   uint32
	Data     uint32
}

// JustPCConditionalAddAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPCConditionalAddAction
type JustPCConditionalAddAction struct {
	SubstThreshold int32
	AddGlyph       uint16
	SubstGlyph     uint16
}

// JustPCDecompositionAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPCDecompositionAction
type JustPCDecompositionAction struct {
	LowerLimit int32
	UpperLimit int32
	Order      uint16
	Count      uint16
	Glyphs     [1]uint16
}

// JustPCDuctilityAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPCDuctilityAction
type JustPCDuctilityAction struct {
	DuctilityAxis  uint32
	MinimumLimit   int32
	NoStretchValue int32
	MaximumLimit   int32
}

// JustPCGlyphRepeatAddAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPCGlyphRepeatAddAction
type JustPCGlyphRepeatAddAction struct {
	Flags uint16
	Glyph uint16
}

// JustPostcompTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustPostcompTable
type JustPostcompTable struct {
	LookupTable SFNTLookupTable
}

// JustTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustTable
type JustTable struct {
	Version           int32
	Format            uint16
	HorizHeaderOffset uint16
	VertHeaderOffset  uint16
}

// JustWidthDeltaEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustWidthDeltaEntry
type JustWidthDeltaEntry struct {
	JustClass         uint32
	BeforeGrowLimit   int32
	BeforeShrinkLimit int32
	AfterGrowLimit    int32
	AfterShrinkLimit  int32
	GrowFlags         JustificationFlags
	ShrinkFlags       JustificationFlags
}

// JustWidthDeltaGroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/JustWidthDeltaGroup
type JustWidthDeltaGroup struct {
	Count   uint32
	Entries [1]JustWidthDeltaEntry
}

// KernFormatSpecificHeader is a C union type.
type KernFormatSpecificHeader [6]uint16

// OrderedList returns the union interpreted as *KernOrderedListHeader.
// The returned pointer aliases the receiver's memory.
func (u *KernFormatSpecificHeader) OrderedList() *KernOrderedListHeader {
	return (*KernOrderedListHeader)(unsafe.Pointer(u))
}

// StateTable returns the union interpreted as *KernStateHeader.
// The returned pointer aliases the receiver's memory.
func (u *KernFormatSpecificHeader) StateTable() *KernStateHeader {
	return (*KernStateHeader)(unsafe.Pointer(u))
}

// SimpleArray returns the union interpreted as *KernSimpleArrayHeader.
// The returned pointer aliases the receiver's memory.
func (u *KernFormatSpecificHeader) SimpleArray() *KernSimpleArrayHeader {
	return (*KernSimpleArrayHeader)(unsafe.Pointer(u))
}

// IndexArray returns the union interpreted as *KernIndexArrayHeader.
// The returned pointer aliases the receiver's memory.
func (u *KernFormatSpecificHeader) IndexArray() *KernIndexArrayHeader {
	return (*KernIndexArrayHeader)(unsafe.Pointer(u))
}

// KernIndexArrayHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernIndexArrayHeader
type KernIndexArrayHeader struct {
	GlyphCount      uint16
	KernValueCount  uint8
	LeftClassCount  uint8
	RightClassCount uint8
	Flags           uint8
	KernValue       [1]int16
	LeftClass       [1]uint8
	RightClass      [1]uint8
	KernIndex       [1]uint8
}

// KernKerningPair
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernKerningPair
type KernKerningPair struct {
	Left  uint16
	Right uint16
}

// KernOffsetTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernOffsetTable
type KernOffsetTable struct {
	FirstGlyph  uint16
	NGlyphs     uint16
	OffsetTable [1]KernArrayOffset
}

// KernOrderedListEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernOrderedListEntry
type KernOrderedListEntry struct {
	Pair  KernKerningPair
	Value KernKerningValue
}

// KernOrderedListHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernOrderedListHeader
type KernOrderedListHeader struct {
	NPairs        uint16
	SearchRange   uint16
	EntrySelector uint16
	RangeShift    uint16
	Table         [1]uint16
}

// KernSimpleArrayHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernSimpleArrayHeader
type KernSimpleArrayHeader struct {
	RowWidth         uint16
	LeftOffsetTable  uint16
	RightOffsetTable uint16
	TheArray         KernArrayOffset
	FirstTable       [1]uint16
}

// KernStateEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernStateEntry
type KernStateEntry struct {
	NewState uint16
	Flags    uint16
}

// KernStateHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernStateHeader
type KernStateHeader struct {
	Header     STHeader
	ValueTable uint16
	FirstTable [1]uint8
}

// KernSubtableHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernSubtableHeader
type KernSubtableHeader struct {
	Length     int32
	StInfo     KernSubtableInfo
	TupleIndex int16
	FsHeader   KernFormatSpecificHeader
}

// KernTableHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernTableHeader
type KernTableHeader struct {
	Version       int32
	NTables       int32
	FirstSubtable [1]uint16
}

// KernVersion0Header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernVersion0Header
type KernVersion0Header struct {
	Version       uint16
	NTables       uint16
	FirstSubtable [1]uint16
}

// KernVersion0SubtableHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KernVersion0SubtableHeader
type KernVersion0SubtableHeader struct {
	Version  uint16
	Length   uint16
	StInfo   KernSubtableInfo
	FsHeader KernFormatSpecificHeader
}

// KerxAnchorPointAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxAnchorPointAction
type KerxAnchorPointAction struct {
	MarkAnchorPoint uint16
	CurrAnchorPoint uint16
}

// KerxControlPointAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxControlPointAction
type KerxControlPointAction struct {
	MarkControlPoint uint16
	CurrControlPoint uint16
}

// KerxControlPointEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxControlPointEntry
type KerxControlPointEntry struct {
	NewState    uint16
	Flags       uint16
	ActionIndex uint16
}

// KerxControlPointHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxControlPointHeader
type KerxControlPointHeader struct {
	Header     STXHeader
	Flags      uint32
	FirstTable [1]uint8
}

// KerxCoordinateAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxCoordinateAction
type KerxCoordinateAction struct {
	MarkX uint16
	MarkY uint16
	CurrX uint16
	CurrY uint16
}

// KerxFormatSpecificHeader is a C union type.
type KerxFormatSpecificHeader [12]uint16

// OrderedList returns the union interpreted as *KerxOrderedListHeader.
// The returned pointer aliases the receiver's memory.
func (u *KerxFormatSpecificHeader) OrderedList() *KerxOrderedListHeader {
	return (*KerxOrderedListHeader)(unsafe.Pointer(u))
}

// StateTable returns the union interpreted as *KerxStateHeader.
// The returned pointer aliases the receiver's memory.
func (u *KerxFormatSpecificHeader) StateTable() *KerxStateHeader {
	return (*KerxStateHeader)(unsafe.Pointer(u))
}

// SimpleArray returns the union interpreted as *KerxSimpleArrayHeader.
// The returned pointer aliases the receiver's memory.
func (u *KerxFormatSpecificHeader) SimpleArray() *KerxSimpleArrayHeader {
	return (*KerxSimpleArrayHeader)(unsafe.Pointer(u))
}

// IndexArray returns the union interpreted as *KerxIndexArrayHeader.
// The returned pointer aliases the receiver's memory.
func (u *KerxFormatSpecificHeader) IndexArray() *KerxIndexArrayHeader {
	return (*KerxIndexArrayHeader)(unsafe.Pointer(u))
}

// ControlPoint returns the union interpreted as *KerxControlPointHeader.
// The returned pointer aliases the receiver's memory.
func (u *KerxFormatSpecificHeader) ControlPoint() *KerxControlPointHeader {
	return (*KerxControlPointHeader)(unsafe.Pointer(u))
}

// KerxIndexArrayHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxIndexArrayHeader
type KerxIndexArrayHeader struct {
	Flags                  uint32
	RowCount               uint16
	ColumnCount            uint16
	RowIndexTableOffset    uint32
	ColumnIndexTableOffset uint32
	KerningArrayOffset     uint32
	KerningVectorOffset    uint32
}

// KerxKerningPair
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxKerningPair
type KerxKerningPair struct {
	Left  uint16
	Right uint16
}

// KerxOrderedListEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxOrderedListEntry
type KerxOrderedListEntry struct {
	Pair  KerxKerningPair
	Value KernKerningValue
}

// KerxOrderedListHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxOrderedListHeader
type KerxOrderedListHeader struct {
	NPairs        uint32
	SearchRange   uint32
	EntrySelector uint32
	RangeShift    uint32
	Table         [1]uint32
}

// KerxSimpleArrayHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxSimpleArrayHeader
type KerxSimpleArrayHeader struct {
	RowWidth         uint32
	LeftOffsetTable  uint32
	RightOffsetTable uint32
	TheArray         KerxArrayOffset
	FirstTable       [1]uint32
}

// KerxStateEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxStateEntry
type KerxStateEntry struct {
	NewState   uint16
	Flags      uint16
	ValueIndex uint16
}

// KerxStateHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxStateHeader
type KerxStateHeader struct {
	Header     STXHeader
	ValueTable uint32
	FirstTable [1]uint8
}

// KerxSubtableHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxSubtableHeader
type KerxSubtableHeader struct {
	Length     uint32
	StInfo     KerxSubtableCoverage
	TupleCount uint32
	FsHeader   KerxFormatSpecificHeader
}

// KerxTableHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/KerxTableHeader
type KerxTableHeader struct {
	Version       int32
	NTables       uint32
	FirstSubtable [1]uint32
}

// LcarCaretClassEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/LcarCaretClassEntry
type LcarCaretClassEntry struct {
	Count    uint16
	Partials [1]uint16
}

// LcarCaretTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/LcarCaretTable
type LcarCaretTable struct {
	Version int32
	Format  uint16
	Lookup  SFNTLookupTable
}

// LtagStringRange
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/LtagStringRange
type LtagStringRange struct {
	Offset uint16
	Length uint16
}

// LtagTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/LtagTable
type LtagTable struct {
	Version  uint32
	Flags    uint32
	NumTags  uint32
	TagRange [1]LtagStringRange
}

// MortChain
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortChain
type MortChain struct {
	DefaultFlags   MortSubtableMaskFlags
	Length         uint32
	NFeatures      uint16
	NSubtables     uint16
	FeatureEntries [1]MortFeatureEntry
}

// MortContextualSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortContextualSubtable
type MortContextualSubtable struct {
	Header                  STHeader
	SubstitutionTableOffset uint16
}

// MortFeatureEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortFeatureEntry
type MortFeatureEntry struct {
	FeatureType     uint16
	FeatureSelector uint16
	EnableFlags     MortSubtableMaskFlags
	DisableFlags    MortSubtableMaskFlags
}

// MortInsertionSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortInsertionSubtable
type MortInsertionSubtable struct {
	Header STHeader
}

// MortLigatureSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortLigatureSubtable
type MortLigatureSubtable struct {
	Header                    STHeader
	LigatureActionTableOffset uint16
	ComponentTableOffset      uint16
	LigatureTableOffset       uint16
}

// MortRearrangementSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortRearrangementSubtable
type MortRearrangementSubtable struct {
	Header STHeader
}

// MortSpecificSubtable is a C union type.
type MortSpecificSubtable [9]uint16

// Rearrangement returns the union interpreted as *MortRearrangementSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MortSpecificSubtable) Rearrangement() *MortRearrangementSubtable {
	return (*MortRearrangementSubtable)(unsafe.Pointer(u))
}

// Contextual returns the union interpreted as *MortContextualSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MortSpecificSubtable) Contextual() *MortContextualSubtable {
	return (*MortContextualSubtable)(unsafe.Pointer(u))
}

// Ligature returns the union interpreted as *MortLigatureSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MortSpecificSubtable) Ligature() *MortLigatureSubtable {
	return (*MortLigatureSubtable)(unsafe.Pointer(u))
}

// Swash returns the union interpreted as *MortSwashSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MortSpecificSubtable) Swash() *MortSwashSubtable {
	return (*MortSwashSubtable)(unsafe.Pointer(u))
}

// Insertion returns the union interpreted as *MortInsertionSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MortSpecificSubtable) Insertion() *MortInsertionSubtable {
	return (*MortInsertionSubtable)(unsafe.Pointer(u))
}

// MortSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortSubtable
type MortSubtable struct {
	Length   uint16
	Coverage uint16
	Flags    MortSubtableMaskFlags
	U        MortSpecificSubtable
}

// MortSwashSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortSwashSubtable
type MortSwashSubtable struct {
	Lookup SFNTLookupTable
}

// MortTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MortTable
type MortTable struct {
	Version int32
	NChains uint32
	Chains  [1]MortChain
}

// MorxChain
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxChain
type MorxChain struct {
	DefaultFlags   MortSubtableMaskFlags
	Length         uint32
	NFeatures      uint32
	NSubtables     uint32
	FeatureEntries [1]MortFeatureEntry
}

// MorxContextualSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxContextualSubtable
type MorxContextualSubtable struct {
	Header                  STXHeader
	SubstitutionTableOffset uint32
}

// MorxInsertionSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxInsertionSubtable
type MorxInsertionSubtable struct {
	Header                    STXHeader
	InsertionGlyphTableOffset uint32
}

// MorxLigatureSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxLigatureSubtable
type MorxLigatureSubtable struct {
	Header                    STXHeader
	LigatureActionTableOffset uint32
	ComponentTableOffset      uint32
	LigatureTableOffset       uint32
}

// MorxRearrangementSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxRearrangementSubtable
type MorxRearrangementSubtable struct {
	Header STXHeader
}

// MorxSpecificSubtable is a C union type.
type MorxSpecificSubtable [14]uint16

// Rearrangement returns the union interpreted as *MorxRearrangementSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MorxSpecificSubtable) Rearrangement() *MorxRearrangementSubtable {
	return (*MorxRearrangementSubtable)(unsafe.Pointer(u))
}

// Contextual returns the union interpreted as *MorxContextualSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MorxSpecificSubtable) Contextual() *MorxContextualSubtable {
	return (*MorxContextualSubtable)(unsafe.Pointer(u))
}

// Ligature returns the union interpreted as *MorxLigatureSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MorxSpecificSubtable) Ligature() *MorxLigatureSubtable {
	return (*MorxLigatureSubtable)(unsafe.Pointer(u))
}

// Swash returns the union interpreted as *MortSwashSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MorxSpecificSubtable) Swash() *MortSwashSubtable {
	return (*MortSwashSubtable)(unsafe.Pointer(u))
}

// Insertion returns the union interpreted as *MorxInsertionSubtable.
// The returned pointer aliases the receiver's memory.
func (u *MorxSpecificSubtable) Insertion() *MorxInsertionSubtable {
	return (*MorxInsertionSubtable)(unsafe.Pointer(u))
}

// MorxSubtable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxSubtable
type MorxSubtable struct {
	Length   uint32
	Coverage uint32
	Flags    MortSubtableMaskFlags
	U        MorxSpecificSubtable
}

// MorxTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/MorxTable
type MorxTable struct {
	Version int32
	NChains uint32
	Chains  [1]MorxChain
}

// OpbdSideValues
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/OpbdSideValues
type OpbdSideValues struct {
	LeftSideShift   int16
	TopSideShift    int16
	RightSideShift  int16
	BottomSideShift int16
}

// OpbdTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/OpbdTable
type OpbdTable struct {
	Version     int32
	Format      OpbdTableFormat
	LookupTable SFNTLookupTable
}

// PropLookupSegment
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/PropLookupSegment
type PropLookupSegment struct {
	LastGlyph  uint16
	FirstGlyph uint16
	Value      uint16
}

// PropLookupSingle
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/PropLookupSingle
type PropLookupSingle struct {
	Glyph uint16
	Props PropCharProperties
}

// PropTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/PropTable
type PropTable struct {
	Version      int32
	Format       uint16
	DefaultProps PropCharProperties
	Lookup       SFNTLookupTable
}

// ROTAGlyphEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/ROTAGlyphEntry
type ROTAGlyphEntry struct {
	GlyphIndexOffset int16
	HBaselineOffset  int16
	VBaselineOffset  int16
}

// ROTAHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/ROTAHeader
type ROTAHeader struct {
	Version    int32
	Flags      uint16
	NMasters   uint16
	FirstGlyph uint16
	LastGlyph  uint16
	Lookup     SFNTLookupTable
}

// SFNTLookupArrayHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupArrayHeader
type SFNTLookupArrayHeader struct {
	LookupValues [1]SFNTLookupValue
}

// SFNTLookupBinarySearchHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupBinarySearchHeader
type SFNTLookupBinarySearchHeader struct {
	UnitSize      uint16
	NUnits        uint16
	SearchRange   uint16
	EntrySelector uint16
	RangeShift    uint16
}

// SFNTLookupFormatSpecificHeader is a C union type.
type SFNTLookupFormatSpecificHeader [8]uint16

// TheArray returns the union interpreted as *SFNTLookupArrayHeader.
// The returned pointer aliases the receiver's memory.
func (u *SFNTLookupFormatSpecificHeader) TheArray() *SFNTLookupArrayHeader {
	return (*SFNTLookupArrayHeader)(unsafe.Pointer(u))
}

// Segment returns the union interpreted as *SFNTLookupSegmentHeader.
// The returned pointer aliases the receiver's memory.
func (u *SFNTLookupFormatSpecificHeader) Segment() *SFNTLookupSegmentHeader {
	return (*SFNTLookupSegmentHeader)(unsafe.Pointer(u))
}

// Single returns the union interpreted as *SFNTLookupSingleHeader.
// The returned pointer aliases the receiver's memory.
func (u *SFNTLookupFormatSpecificHeader) Single() *SFNTLookupSingleHeader {
	return (*SFNTLookupSingleHeader)(unsafe.Pointer(u))
}

// TrimmedArray returns the union interpreted as *SFNTLookupTrimmedArrayHeader.
// The returned pointer aliases the receiver's memory.
func (u *SFNTLookupFormatSpecificHeader) TrimmedArray() *SFNTLookupTrimmedArrayHeader {
	return (*SFNTLookupTrimmedArrayHeader)(unsafe.Pointer(u))
}

// Vector returns the union interpreted as *SFNTLookupVectorHeader.
// The returned pointer aliases the receiver's memory.
func (u *SFNTLookupFormatSpecificHeader) Vector() *SFNTLookupVectorHeader {
	return (*SFNTLookupVectorHeader)(unsafe.Pointer(u))
}

// SFNTLookupSegment
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupSegment
type SFNTLookupSegment struct {
	LastGlyph  uint16
	FirstGlyph uint16
	Value      [1]uint16
}

// SFNTLookupSegmentHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupSegmentHeader
type SFNTLookupSegmentHeader struct {
	BinSearch SFNTLookupBinarySearchHeader
	Segments  [1]SFNTLookupSegment
}

// SFNTLookupSingle
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupSingle
type SFNTLookupSingle struct {
	Glyph uint16
	Value [1]uint16
}

// SFNTLookupSingleHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupSingleHeader
type SFNTLookupSingleHeader struct {
	BinSearch SFNTLookupBinarySearchHeader
	Entries   [1]SFNTLookupSingle
}

// SFNTLookupTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupTable
type SFNTLookupTable struct {
	Format   SFNTLookupTableFormat
	FsHeader SFNTLookupFormatSpecificHeader
}

// SFNTLookupTrimmedArrayHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupTrimmedArrayHeader
type SFNTLookupTrimmedArrayHeader struct {
	FirstGlyph uint16
	Count      uint16
	ValueArray [1]SFNTLookupValue
}

// SFNTLookupVectorHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/SFNTLookupVectorHeader
type SFNTLookupVectorHeader struct {
	ValueSize  uint16
	FirstGlyph uint16
	Count      uint16
	Values     [1]uint8
}

// STClassTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STClassTable
type STClassTable struct {
	FirstGlyph uint16
	NGlyphs    uint16
	Classes    [1]STClass
}

// STEntryOne
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STEntryOne
type STEntryOne struct {
	NewState uint16
	Flags    uint16
	Offset1  uint16
}

// STEntryTwo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STEntryTwo
type STEntryTwo struct {
	NewState uint16
	Flags    uint16
	Offset1  uint16
	Offset2  uint16
}

// STEntryZero
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STEntryZero
type STEntryZero struct {
	NewState uint16
	Flags    uint16
}

// STHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STHeader
type STHeader struct {
	Filler           uint8
	NClasses         STClass
	ClassTableOffset uint16
	StateArrayOffset uint16
	EntryTableOffset uint16
}

// STXEntryOne
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STXEntryOne
type STXEntryOne struct {
	NewState STXStateIndex
	Flags    uint16
	Index1   uint16
}

// STXEntryTwo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STXEntryTwo
type STXEntryTwo struct {
	NewState STXStateIndex
	Flags    uint16
	Index1   uint16
	Index2   uint16
}

// STXEntryZero
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STXEntryZero
type STXEntryZero struct {
	NewState STXStateIndex
	Flags    uint16
}

// STXHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/STXHeader
type STXHeader struct {
	NClasses         uint32
	ClassTableOffset uint32
	StateArrayOffset uint32
	EntryTableOffset uint32
}

// TrakTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/TrakTable
type TrakTable struct {
	Version     int32
	Format      uint16
	HorizOffset uint16
	VertOffset  uint16
}

// TrakTableData
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/TrakTableData
type TrakTableData struct {
	NTracks         uint16
	NSizes          uint16
	SizeTableOffset uint32
	TrakTable       [1]TrakTableEntry
}

// TrakTableEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/TrakTableEntry
type TrakTableEntry struct {
	Track          int32
	NameTableIndex uint16
	SizesOffset    uint16
}

// SfntCMapEncoding
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntCMapEncoding
type SfntCMapEncoding struct {
	PlatformID uint16
	ScriptID   uint16
	Offset     uint32
}

// SfntCMapExtendedSubHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntCMapExtendedSubHeader
type SfntCMapExtendedSubHeader struct {
	Format   uint16
	Reserved uint16
	Length   uint32
	Language uint32
}

// SfntCMapHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntCMapHeader
type SfntCMapHeader struct {
	Version   uint16
	NumTables uint16
	Encoding  [1]SfntCMapEncoding
}

// SfntCMapSubHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntCMapSubHeader
type SfntCMapSubHeader struct {
	Format     uint16
	Length     uint16
	LanguageID uint16
}

// SfntDescriptorHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntDescriptorHeader
type SfntDescriptorHeader struct {
	Version         int32
	DescriptorCount int32
	Descriptor      [1]SfntFontDescriptor
}

// SfntDirectory
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntDirectory
type SfntDirectory struct {
	Format        uint32
	NumOffsets    uint16
	SearchRange   uint16
	EntrySelector uint16
	RangeShift    uint16
	Table         [1]SfntDirectoryEntry
}

// SfntDirectoryEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntDirectoryEntry
type SfntDirectoryEntry struct {
	TableTag uint32
	CheckSum uint32
	Offset   uint32
	Length   uint32
}

// SfntFeatureHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntFeatureHeader
type SfntFeatureHeader struct {
	Version          int32
	FeatureNameCount uint16
	FeatureSetCount  uint16
	Reserved         int32
	Names            [1]SfntFeatureName
	Settings         [1]SfntFontFeatureSetting
	Runs             [1]SfntFontRunFeature
}

// SfntFeatureName
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntFeatureName
type SfntFeatureName struct {
	FeatureType      uint16
	SettingCount     uint16
	OffsetToSettings int32
	FeatureFlags     uint16
	NameID           int16
}

// SfntFontDescriptor
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntFontDescriptor
type SfntFontDescriptor struct {
	Name  uint32
	Value int32
}

// SfntFontFeatureSetting
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntFontFeatureSetting
type SfntFontFeatureSetting struct {
	Setting uint16
	NameID  int16
}

// SfntFontRunFeature
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntFontRunFeature
type SfntFontRunFeature struct {
	FeatureType uint16
	Setting     uint16
}

// SfntInstance
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntInstance
type SfntInstance struct {
	NameID int16
	Flags  int16
	Coord  [1]int32
}

// SfntNameHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntNameHeader
type SfntNameHeader struct {
	Format       uint16
	Count        uint16
	StringOffset uint16
	Rec          [1]SfntNameRecord
}

// SfntNameRecord
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntNameRecord
type SfntNameRecord struct {
	PlatformID uint16
	ScriptID   uint16
	LanguageID uint16
	NameID     uint16
	Length     uint16
	Offset     uint16
}

// SfntVariationAxis
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntVariationAxis
type SfntVariationAxis struct {
	AxisTag      uint32
	MinValue     int32
	DefaultValue int32
	MaxValue     int32
	Flags        int16
	NameID       int16
}

// SfntVariationHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreText/sfntVariationHeader
type SfntVariationHeader struct {
	Version        int32
	OffsetToData   uint16
	CountSizePairs uint16
	AxisCount      uint16
	AxisSize       uint16
	InstanceCount  uint16
	InstanceSize   uint16
	Axis           [1]SfntVariationAxis
	Instance       [1]SfntInstance
}
