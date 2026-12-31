package direction

type Type uint8

var Types = struct {
	Unspecified Type
	Credit      Type
	Debit       Type
}{
	Unspecified: 0,
	Credit:      1,
	Debit:       2,
}
