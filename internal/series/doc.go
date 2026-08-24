// Package series combines several flotation tanks arranged in series.
//
// In a series configuration the tailings of one cell become the feed of the
// next. If the first cell recovers a fraction R1 of the original feed, then the
// fraction still in the pulp is (1 - R1); the second cell recovers a fraction
// R2 of that remainder, i.e. (1 - R1) * R2 of the original feed. The overall
// recovery is therefore the serial combination
//
//	R_total = R1 + (1 - R1) * R2
//
// and for N cells
//
//	R_total = 1 - Product_{i} (1 - R_i).
//
// This is the correct way to stack stages. It must not be confused with adding
// the times of two cells inside a single exponential while still reporting
// "two stages": the serial form above is what the model pins down.
package series
