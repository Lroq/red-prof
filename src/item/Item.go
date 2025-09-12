package item

type Item struct {
	Name        string
	Description string
	Price       int
	Quantity    int
	UseEffects  func(hero any) `json:"-"`
}
