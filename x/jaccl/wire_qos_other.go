//go:build !(darwin && arm64)

package jaccl

func wireQoSPromotionCount() uint64 { return 0 }
