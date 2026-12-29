package types

type DateTime struct{}

func NowDateTime() DateTime     { return DateTime{} }
func (DateTime) String() string { return "" }
