package transaction

type ID int64

func (id ID) Int64() int64 {
	return int64(id)
}
